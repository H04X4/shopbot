package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

const promoColumns = `p.id, p.code, p.title, p.kind, p.value, p.max_discount, p.min_order, p.first_order_only,
	p.max_uses, p.per_customer, p.starts_at, p.expires_at, p.is_active, p.show_in_shop, p.batch, p.created_at`

// promoStats adds usage counters to a promo query.
const promoStats = `,
	(SELECT count(*) FROM promo_redemptions r WHERE r.promo_id = p.id AND r.released_at IS NULL),
	(SELECT count(*) FROM promo_redemptions r JOIN orders o ON o.id = r.order_id
		WHERE r.promo_id = p.id AND o.status IN ('paid', 'completed')),
	(SELECT COALESCE(sum(r.discount), 0) FROM promo_redemptions r JOIN orders o ON o.id = r.order_id
		WHERE r.promo_id = p.id AND o.status IN ('paid', 'completed'))`

func scanPromo(row pgx.Row, withStats bool) (domain.Promo, error) {
	var (
		p    domain.Promo
		kind string
	)
	dest := []any{&p.ID, &p.Code, &p.Title, &kind, &p.Value, &p.MaxDiscount, &p.MinOrder, &p.FirstOrderOnly,
		&p.MaxUses, &p.PerCustomer, &p.StartsAt, &p.ExpiresAt, &p.IsActive, &p.ShowInShop, &p.Batch, &p.CreatedAt}
	if withStats {
		dest = append(dest, &p.Uses, &p.PaidUses, &p.DiscountTotal)
	}
	err := row.Scan(dest...)
	p.Kind = contracts.PromoKind(kind)
	return p, err
}

func collectPromos(rows pgx.Rows, withStats bool) ([]domain.Promo, error) {
	defer rows.Close()
	out := []domain.Promo{}
	for rows.Next() {
		p, err := scanPromo(rows, withStats)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ListPromos returns single codes with statistics and a summary per batch.
func (r *Postgres) ListPromos(ctx context.Context) (contracts.PromoList, error) {
	var list contracts.PromoList
	rows, err := r.pool.Query(ctx, `SELECT `+promoColumns+promoStats+` FROM promos p WHERE p.batch = '' ORDER BY p.created_at DESC`)
	if err != nil {
		return list, err
	}
	if list.Promos, err = collectPromos(rows, true); err != nil {
		return list, err
	}

	rows, err = r.pool.Query(ctx, `
		SELECT DISTINCT ON (p.batch) p.batch,
			(SELECT count(*) FROM promos b WHERE b.batch = p.batch),
			(SELECT count(DISTINCT r.promo_id) FROM promo_redemptions r JOIN promos b ON b.id = r.promo_id
				WHERE b.batch = p.batch AND r.released_at IS NULL),
			`+promoColumns+`
		FROM promos p WHERE p.batch <> '' ORDER BY p.batch, p.id`)
	if err != nil {
		return list, err
	}
	defer rows.Close()
	list.Batches = []contracts.PromoBatch{}
	for rows.Next() {
		var (
			b    contracts.PromoBatch
			kind string
			t    = &b.Template
		)
		if err := rows.Scan(&b.Batch, &b.Count, &b.Used, &t.ID, &t.Code, &t.Title, &kind, &t.Value, &t.MaxDiscount,
			&t.MinOrder, &t.FirstOrderOnly, &t.MaxUses, &t.PerCustomer, &t.StartsAt, &t.ExpiresAt, &t.IsActive,
			&t.ShowInShop, &t.Batch, &t.CreatedAt); err != nil {
			return list, err
		}
		t.Kind = contracts.PromoKind(kind)
		list.Batches = append(list.Batches, b)
	}
	return list, rows.Err()
}

func (r *Postgres) PromosInBatch(ctx context.Context, batch string) ([]domain.Promo, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+promoColumns+promoStats+` FROM promos p WHERE p.batch = $1 ORDER BY p.id`, batch)
	if err != nil {
		return nil, err
	}
	return collectPromos(rows, true)
}

func (r *Postgres) PromoByCode(ctx context.Context, code string) (domain.Promo, error) {
	p, err := scanPromo(r.pool.QueryRow(ctx, `SELECT `+promoColumns+` FROM promos p WHERE p.code = $1`, code), false)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrPromoNotFound
	}
	return p, err
}

func (r *Postgres) PromoByID(ctx context.Context, id int64) (domain.Promo, error) {
	p, err := scanPromo(r.pool.QueryRow(ctx, `SELECT `+promoColumns+promoStats+` FROM promos p WHERE p.id = $1`, id), true)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

// CreatePromos inserts promos in one transaction (a batch is all or nothing).
func (r *Postgres) CreatePromos(ctx context.Context, promos []domain.Promo, createdBy int64) ([]domain.Promo, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		for i := range promos {
			p := &promos[i]
			err := tx.QueryRow(ctx, `
				INSERT INTO promos (code, title, kind, value, max_discount, min_order, first_order_only, max_uses,
					per_customer, starts_at, expires_at, is_active, show_in_shop, batch, created_by)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
				RETURNING id, created_at`,
				p.Code, p.Title, string(p.Kind), p.Value, p.MaxDiscount, p.MinOrder, p.FirstOrderOnly, p.MaxUses,
				p.PerCustomer, p.StartsAt, p.ExpiresAt, p.IsActive, p.ShowInShop, p.Batch, createdBy,
			).Scan(&p.ID, &p.CreatedAt)
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					return fmt.Errorf("%w: промокод %s уже существует", domain.ErrConflict, p.Code)
				}
				return err
			}
		}
		return nil
	})
	return promos, err
}

func (r *Postgres) UpdatePromo(ctx context.Context, p domain.Promo) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE promos SET code = $2, title = $3, kind = $4, value = $5, max_discount = $6, min_order = $7,
			first_order_only = $8, max_uses = $9, per_customer = $10, starts_at = $11, expires_at = $12,
			is_active = $13, show_in_shop = $14
		WHERE id = $1`,
		p.ID, p.Code, p.Title, string(p.Kind), p.Value, p.MaxDiscount, p.MinOrder, p.FirstOrderOnly,
		p.MaxUses, p.PerCustomer, p.StartsAt, p.ExpiresAt, p.IsActive, p.ShowInShop)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: такой промокод уже существует", domain.ErrConflict)
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeletePromo removes an unused promo; used ones can only be switched off.
func (r *Postgres) DeletePromo(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM promos WHERE id = $1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return fmt.Errorf("%w: промокод уже применяли в заказах — его можно только выключить", domain.ErrConflict)
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeleteBatch removes unused codes of a batch and switches off the used ones.
func (r *Postgres) DeleteBatch(ctx context.Context, batch string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			DELETE FROM promos p WHERE p.batch = $1
				AND NOT EXISTS (SELECT 1 FROM promo_redemptions r WHERE r.promo_id = p.id)`, batch); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE promos SET is_active = FALSE WHERE batch = $1`, batch)
		return err
	})
}

// ShopPromos returns active promos marked "show in shop".
func (r *Postgres) ShopPromos(ctx context.Context, now time.Time) ([]domain.Promo, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+promoColumns+promoStats+` FROM promos p
		WHERE p.is_active AND p.show_in_shop
			AND (p.starts_at IS NULL OR p.starts_at <= $1) AND (p.expires_at IS NULL OR p.expires_at > $1)
		ORDER BY p.created_at DESC LIMIT 5`, now)
	if err != nil {
		return nil, err
	}
	return collectPromos(rows, true)
}

// PromoUsage counts active uses of a promo: in total and by the customer.
func (r *Postgres) PromoUsage(ctx context.Context, promoID, customerID int64) (total, byCustomer int, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE customer_id = $2)
		FROM promo_redemptions WHERE promo_id = $1 AND released_at IS NULL`, promoID, customerID).Scan(&total, &byCustomer)
	return
}

// IsFirstOrder reports whether the customer has no orders except cancelled or unpaid ones.
func (r *Postgres) IsFirstOrder(ctx context.Context, customerID int64) (bool, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM orders WHERE customer_id = $1 AND status NOT IN ('cancelled', 'expired')`,
		customerID).Scan(&n)
	return n == 0, err
}

// checkPromoUse locks the promo and re-checks the limits inside the order transaction.
func checkPromoUse(ctx context.Context, tx pgx.Tx, use *domain.PromoUse, customerID int64) error {
	var active bool
	err := tx.QueryRow(ctx, `SELECT is_active FROM promos WHERE id = $1 FOR UPDATE`, use.PromoID).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
		return domain.ErrPromoNotFound
	}
	if err != nil {
		return err
	}
	var total, byCustomer, otherOrders int
	if err := tx.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM promo_redemptions WHERE promo_id = $1 AND released_at IS NULL),
			(SELECT count(*) FROM promo_redemptions WHERE promo_id = $1 AND released_at IS NULL AND customer_id = $2),
			(SELECT count(*) FROM orders WHERE customer_id = $2 AND status NOT IN ('cancelled', 'expired'))`,
		use.PromoID, customerID).Scan(&total, &byCustomer, &otherOrders); err != nil {
		return err
	}
	switch {
	case use.MaxUses > 0 && total >= use.MaxUses:
		return domain.ErrPromoExhausted
	case use.PerCustomer > 0 && byCustomer >= use.PerCustomer:
		return domain.ErrPromoUsedUp
	case use.FirstOrderOnly && otherOrders > 0:
		return domain.ErrPromoFirstOnly
	}
	return nil
}
