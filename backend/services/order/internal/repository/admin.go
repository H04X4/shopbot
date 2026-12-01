package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

// ListAll returns orders of every customer, newest first, and the total count.
func (r *Postgres) ListAll(ctx context.Context, f domain.AdminFilter) ([]domain.Order, int, error) {
	var (
		where []string
		args  []any
	)
	if len(f.Statuses) > 0 {
		ss := make([]string, len(f.Statuses))
		for i, s := range f.Statuses {
			ss[i] = string(s)
		}
		args = append(args, ss)
		where = append(where, fmt.Sprintf("status = ANY($%d)", len(args)))
	}
	if q := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(f.Query, "#"), "@")); q != "" {
		args = append(args, strings.ToUpper(q), "%"+escapeLike(q)+"%", q)
		n := len(args)
		match := fmt.Sprintf(
			"code = $%d OR customer_username ILIKE $%d OR customer_first_name ILIKE $%d OR customer_id::text = $%d"+
				" OR delivery->>'full_name' ILIKE $%d",
			n-2, n-1, n-1, n, n-1)
		if digits := onlyDigits(q); len(digits) >= 4 { // part of a phone number
			args = append(args, "%"+digits+"%")
			match += fmt.Sprintf(" OR delivery->>'phone' LIKE $%d", len(args))
		}
		where = append(where, "("+match+")")
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM orders`+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	rows, err := r.pool.Query(ctx, `SELECT `+orderColumns+` FROM orders`+cond+
		fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	orders := []domain.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		orders = append(orders, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return orders, total, r.loadItems(ctx, orders)
}

const revenueStatuses = `('paid','completed')`

func (r *Postgres) period(ctx context.Context, since time.Time) (contracts.Period, error) {
	var p contracts.Period
	err := r.pool.QueryRow(ctx, `
		SELECT count(*),
			count(*) FILTER (WHERE status IN `+revenueStatuses+`),
			COALESCE(sum(total) FILTER (WHERE status IN `+revenueStatuses+`), 0),
			count(DISTINCT customer_id),
			count(DISTINCT customer_id) FILTER (WHERE status IN `+revenueStatuses+`)
		FROM orders WHERE created_at >= $1`, since).Scan(&p.Orders, &p.Paid, &p.Revenue, &p.Customers, &p.Buyers)
	if p.Paid > 0 {
		p.AvgCheck = p.Revenue / int64(p.Paid)
	}
	return p, err
}

// Stats aggregates sales for the admin dashboard in the shop time zone.
func (r *Postgres) Stats(ctx context.Context, now time.Time, loc *time.Location, days int) (contracts.Stats, error) {
	var (
		st    contracts.Stats
		err   error
		local = now.In(loc)
		today = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	)
	if st.Today, err = r.period(ctx, today); err != nil {
		return st, err
	}
	if st.Week, err = r.period(ctx, today.AddDate(0, 0, -6)); err != nil {
		return st, err
	}
	if st.Month, err = r.period(ctx, today.AddDate(0, 0, -29)); err != nil {
		return st, err
	}
	if st.Total, err = r.period(ctx, time.Unix(0, 0)); err != nil {
		return st, err
	}
	if err = r.pool.QueryRow(ctx, `SELECT count(DISTINCT customer_id) FROM orders`).Scan(&st.Customers); err != nil {
		return st, err
	}

	st.ByStatus = map[contracts.OrderStatus]int{}
	rows, err := r.pool.Query(ctx, `SELECT status, count(*) FROM orders GROUP BY status`)
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			rows.Close()
			return st, err
		}
		st.ByStatus[contracts.OrderStatus(s)] = n
	}
	rows.Close()

	from := today.AddDate(0, 0, -(days - 1))
	rows, err = r.pool.Query(ctx, `
		SELECT to_char(d, 'YYYY-MM-DD'), count(o.id),
			COALESCE(sum(o.total) FILTER (WHERE o.status IN `+revenueStatuses+`), 0)
		FROM generate_series($1::date, $2::date, interval '1 day') AS d
		LEFT JOIN orders o ON (o.created_at AT TIME ZONE $3)::date = d::date
		GROUP BY d ORDER BY d`,
		from.Format("2006-01-02"), today.Format("2006-01-02"), loc.String())
	if err != nil {
		return st, err
	}
	st.Daily, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (contracts.DailyStat, error) {
		var d contracts.DailyStat
		return d, row.Scan(&d.Date, &d.Orders, &d.Revenue)
	})
	if err != nil {
		return st, err
	}

	rows, err = r.pool.Query(ctx, `
		SELECT i.product_id, max(i.name), max(i.icon), max(array_to_string(i.gradient, ',')),
			sum(i.quantity), sum(i.subtotal)
		FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE o.status IN `+revenueStatuses+` AND o.created_at >= $1
		GROUP BY i.product_id ORDER BY sum(i.subtotal) DESC LIMIT 5`, today.AddDate(0, 0, -29))
	if err != nil {
		return st, err
	}
	st.TopProducts, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (contracts.TopProduct, error) {
		var (
			p        contracts.TopProduct
			gradient string
		)
		if err := row.Scan(&p.ProductID, &p.Name, &p.Icon, &gradient, &p.Quantity, &p.Revenue); err != nil {
			return p, err
		}
		if gradient != "" {
			p.Gradient = strings.Split(gradient, ",")
		}
		return p, nil
	})
	return st, err
}

// Setting returns a stored value; ok is false when it was never set.
func (r *Postgres) Setting(ctx context.Context, key string) (string, bool, error) {
	var v string
	err := r.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}

func (r *Postgres) SetSetting(ctx context.Context, key, value string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, key, value)
	return err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
