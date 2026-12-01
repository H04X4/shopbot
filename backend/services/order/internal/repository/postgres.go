// Package repository persists orders in PostgreSQL. Every state change is
// written together with its event into the outbox table in one transaction.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

const orderColumns = `id, code, customer_id, customer_username, customer_first_name, customer_last_name,
	customer_language, total, currency, status, comment, requisites, payment_deadline,
	receipt_file_id, receipt_file_name, receipt_submitted_at, cancel_reason, created_at, updated_at,
	subtotal, discount, promo_code, delivery`

func scanOrder(row pgx.Row) (domain.Order, error) {
	var (
		o                  domain.Order
		status             string
		receiptFileID      string
		receiptFileName    string
		receiptSubmittedAt *time.Time
		delivery           []byte
	)
	err := row.Scan(&o.ID, &o.Code, &o.Customer.ID, &o.Customer.Username, &o.Customer.FirstName,
		&o.Customer.LastName, &o.Customer.LanguageCode, &o.Total, &o.Currency, &status, &o.Comment,
		&o.Requisites, &o.PaymentDeadline, &receiptFileID, &receiptFileName, &receiptSubmittedAt,
		&o.CancelReason, &o.CreatedAt, &o.UpdatedAt, &o.Subtotal, &o.Discount, &o.PromoCode, &delivery)
	if err != nil {
		return o, err
	}
	if len(delivery) > 0 {
		o.Delivery = &contracts.Delivery{}
		if err := json.Unmarshal(delivery, o.Delivery); err != nil {
			return o, fmt.Errorf("order %d delivery: %w", o.ID, err)
		}
	}
	o.Status = contracts.OrderStatus(status)
	if receiptFileID != "" && receiptSubmittedAt != nil {
		o.Receipt = &contracts.Receipt{FileID: receiptFileID, FileName: receiptFileName, SubmittedAt: *receiptSubmittedAt}
	}
	o.Items = []contracts.OrderItem{}
	o.History = []contracts.StatusChange{}
	return o, nil
}

// Create inserts a new order with its items, the first history record and the
// "created" event. It returns domain.ErrDuplicateCode when the code is taken.
// With a promo, its limits are re-checked under a row lock and the use is
// recorded in the same transaction.
func (r *Postgres) Create(ctx context.Context, o *domain.Order, evt contracts.OrderEvent, use *domain.PromoUse) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if use != nil {
			if err := checkPromoUse(ctx, tx, use, o.Customer.ID); err != nil {
				return err
			}
		}
		var delivery []byte
		if o.Delivery != nil {
			var err error
			if delivery, err = json.Marshal(o.Delivery); err != nil {
				return err
			}
		}
		err := tx.QueryRow(ctx, `
			INSERT INTO orders (code, customer_id, customer_username, customer_first_name, customer_last_name,
				customer_language, total, currency, status, comment, created_at, updated_at,
				subtotal, discount, promo_code, delivery)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11,$12,$13,$14,$15)
			RETURNING id`,
			o.Code, o.Customer.ID, o.Customer.Username, o.Customer.FirstName, o.Customer.LastName,
			o.Customer.LanguageCode, o.Total, o.Currency, string(o.Status), o.Comment, o.CreatedAt,
			o.Subtotal, o.Discount, o.PromoCode, delivery,
		).Scan(&o.ID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return domain.ErrDuplicateCode
			}
			return fmt.Errorf("insert order: %w", err)
		}

		rows := make([][]any, 0, len(o.Items))
		for i, it := range o.Items {
			gradient := it.Gradient
			if gradient == nil {
				gradient = []string{}
			}
			rows = append(rows, []any{o.ID, i, it.ProductID, it.Name, it.Icon, it.ImageURL, gradient, it.Price, it.Quantity, it.Subtotal})
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"order_items"},
			[]string{"order_id", "position", "product_id", "name", "icon", "image_url", "gradient", "price", "quantity", "subtotal"},
			pgx.CopyFromRows(rows),
		); err != nil {
			return fmt.Errorf("insert items: %w", err)
		}

		for _, h := range o.History {
			if err := insertHistory(ctx, tx, o.ID, h); err != nil {
				return err
			}
		}

		if use != nil {
			if _, err := tx.Exec(ctx,
				`INSERT INTO promo_redemptions (order_id, promo_id, customer_id, discount) VALUES ($1,$2,$3,$4)`,
				o.ID, use.PromoID, o.Customer.ID, use.Discount); err != nil {
				return fmt.Errorf("record promo use: %w", err)
			}
		}

		evt.Order = *o
		return insertOutbox(ctx, tx, evt)
	})
}

// Update persists a status change. The update only succeeds when the order is
// still in status `from`, which protects against concurrent admin actions.
func (r *Postgres) Update(ctx context.Context, o domain.Order, from contracts.OrderStatus, change contracts.StatusChange, evt contracts.OrderEvent) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var (
			receiptFileID, receiptFileName string
			receiptSubmittedAt             *time.Time
		)
		if o.Receipt != nil {
			receiptFileID, receiptFileName = o.Receipt.FileID, o.Receipt.FileName
			receiptSubmittedAt = &o.Receipt.SubmittedAt
		}

		tag, err := tx.Exec(ctx, `
			UPDATE orders SET
				status = $3, requisites = $4, payment_deadline = $5,
				receipt_file_id = $6, receipt_file_name = $7, receipt_submitted_at = $8,
				cancel_reason = $9, updated_at = $10
			WHERE id = $1 AND status = $2`,
			o.ID, string(from), string(o.Status), o.Requisites, o.PaymentDeadline,
			receiptFileID, receiptFileName, receiptSubmittedAt, o.CancelReason, o.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrConflict
		}
		if err := insertHistory(ctx, tx, o.ID, change); err != nil {
			return err
		}
		// A cancelled or unpaid order gives the promo code back.
		if o.Status == contracts.StatusCancelled || o.Status == contracts.StatusExpired {
			if _, err := tx.Exec(ctx,
				`UPDATE promo_redemptions SET released_at = now() WHERE order_id = $1 AND released_at IS NULL`, o.ID); err != nil {
				return fmt.Errorf("release promo: %w", err)
			}
		}
		return insertOutbox(ctx, tx, evt)
	})
}

func insertHistory(ctx context.Context, tx pgx.Tx, orderID int64, h contracts.StatusChange) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO order_status_history (order_id, status, actor, note, created_at) VALUES ($1,$2,$3,$4,$5)`,
		orderID, string(h.Status), string(h.Actor), h.Note, h.At)
	if err != nil {
		return fmt.Errorf("insert history: %w", err)
	}
	return nil
}

func insertOutbox(ctx context.Context, tx pgx.Tx, evt contracts.OrderEvent) error {
	payload, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO outbox (event_id, subject, payload, created_at) VALUES ($1,$2,$3,$4)`,
		evt.ID, evt.Type.Subject(), payload, evt.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}
	return nil
}

// Get returns an order with its items and status history.
func (r *Postgres) Get(ctx context.Context, id int64) (domain.Order, error) {
	return r.getBy(ctx, "id = $1", id)
}

func (r *Postgres) GetByCode(ctx context.Context, code string) (domain.Order, error) {
	return r.getBy(ctx, "code = $1", code)
}

func (r *Postgres) getBy(ctx context.Context, where string, arg any) (domain.Order, error) {
	o, err := scanOrder(r.pool.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE `+where, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}

	orders := []domain.Order{o}
	if err := r.loadItems(ctx, orders); err != nil {
		return domain.Order{}, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT status, actor, note, created_at FROM order_status_history WHERE order_id = $1 ORDER BY id`, o.ID)
	if err != nil {
		return domain.Order{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var h contracts.StatusChange
		var status, actor string
		if err := rows.Scan(&status, &actor, &h.Note, &h.At); err != nil {
			return domain.Order{}, err
		}
		h.Status, h.Actor = contracts.OrderStatus(status), contracts.Actor(actor)
		orders[0].History = append(orders[0].History, h)
	}
	return orders[0], rows.Err()
}

// ListByCustomer returns the newest orders of a customer, optionally filtered by status.
func (r *Postgres) ListByCustomer(ctx context.Context, customerID int64, statuses []contracts.OrderStatus, limit int) ([]domain.Order, error) {
	args := []any{customerID, limit}
	query := `SELECT ` + orderColumns + ` FROM orders WHERE customer_id = $1`
	if len(statuses) > 0 {
		ss := make([]string, len(statuses))
		for i, s := range statuses {
			ss[i] = string(s)
		}
		args = append(args, ss)
		query += ` AND status = ANY($3)`
	}
	query += ` ORDER BY created_at DESC LIMIT $2`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	orders := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, r.loadItems(ctx, orders)
}

// CountActive returns the number of non-final orders of a customer.
func (r *Postgres) CountActive(ctx context.Context, customerID int64) (int, error) {
	ss := make([]string, len(domain.ActiveStatuses))
	for i, s := range domain.ActiveStatuses {
		ss[i] = string(s)
	}
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM orders WHERE customer_id = $1 AND status = ANY($2)`, customerID, ss).Scan(&n)
	return n, err
}

// ListOverdue returns ids of orders whose payment deadline has passed.
func (r *Postgres) ListOverdue(ctx context.Context, now time.Time, limit int) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id FROM orders
		WHERE status = $1 AND payment_deadline < $2
		ORDER BY payment_deadline LIMIT $3`,
		string(contracts.StatusAwaitingPayment), now, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (r *Postgres) loadItems(ctx context.Context, orders []domain.Order) error {
	if len(orders) == 0 {
		return nil
	}
	idx := make(map[int64]int, len(orders))
	ids := make([]int64, len(orders))
	for i, o := range orders {
		idx[o.ID] = i
		ids[i] = o.ID
	}

	rows, err := r.pool.Query(ctx, `
		SELECT order_id, product_id, name, icon, image_url, gradient, price, quantity, subtotal
		FROM order_items WHERE order_id = ANY($1) ORDER BY order_id, position`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var orderID int64
		var it contracts.OrderItem
		if err := rows.Scan(&orderID, &it.ProductID, &it.Name, &it.Icon, &it.ImageURL, &it.Gradient, &it.Price, &it.Quantity, &it.Subtotal); err != nil {
			return err
		}
		i := idx[orderID]
		orders[i].Items = append(orders[i].Items, it)
	}
	return rows.Err()
}
