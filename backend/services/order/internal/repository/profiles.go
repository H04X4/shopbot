package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"shopbot/pkg/contracts"
)

// Profile returns the saved delivery data; an empty profile when there is none.
func (r *Postgres) Profile(ctx context.Context, customerID int64) (contracts.Profile, error) {
	var (
		p  contracts.Profile
		at time.Time
	)
	err := r.pool.QueryRow(ctx, `
		SELECT full_name, phone, city, address, apartment, postcode, comment, updated_at
		FROM customer_profiles WHERE customer_id = $1`, customerID,
	).Scan(&p.FullName, &p.Phone, &p.City, &p.Address, &p.Apartment, &p.Postcode, &p.Comment, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	p.UpdatedAt = &at
	return p, nil
}

// SaveProfile creates or replaces the customer's delivery data.
func (r *Postgres) SaveProfile(ctx context.Context, customerID int64, d contracts.Delivery) (time.Time, error) {
	var at time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO customer_profiles (customer_id, full_name, phone, city, address, apartment, postcode, comment, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8, now())
		ON CONFLICT (customer_id) DO UPDATE SET full_name = EXCLUDED.full_name, phone = EXCLUDED.phone,
			city = EXCLUDED.city, address = EXCLUDED.address, apartment = EXCLUDED.apartment,
			postcode = EXCLUDED.postcode, comment = EXCLUDED.comment, updated_at = now()
		RETURNING updated_at`,
		customerID, d.FullName, d.Phone, d.City, d.Address, d.Apartment, d.Postcode, d.Comment,
	).Scan(&at)
	return at, err
}
