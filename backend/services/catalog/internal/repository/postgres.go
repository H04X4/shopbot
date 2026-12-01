// Package repository persists the catalog in PostgreSQL.
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"shopbot/catalog/internal/domain"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

// ListCategories returns categories that have visible products, or all of
// them with product counts when all is true (admin panel).
func (r *Postgres) ListCategories(ctx context.Context, all bool) ([]domain.Category, error) {
	query := `
		SELECT c.id, c.slug, c.title, c.icon, c.sort,
			(SELECT count(*) FROM products p WHERE p.category_id = c.id)
		FROM categories c`
	if !all {
		query += ` WHERE EXISTS (SELECT 1 FROM products p WHERE p.category_id = c.id AND p.is_active)`
	}
	query += ` ORDER BY c.sort, c.id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Category{}
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Title, &c.Icon, &c.Sort, &c.ProductsCount); err != nil {
			return nil, err
		}
		if !all {
			c.ProductsCount = 0
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Postgres) CreateCategory(ctx context.Context, c domain.Category) (domain.Category, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO categories (slug, title, icon, sort) VALUES ($1,$2,$3,$4) RETURNING id`,
		c.Slug, c.Title, c.Icon, c.Sort).Scan(&c.ID)
	return c, mapErr(err)
}

func (r *Postgres) UpdateCategory(ctx context.Context, c domain.Category) (domain.Category, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE categories SET slug = $2, title = $3, icon = $4, sort = $5 WHERE id = $1`,
		c.ID, c.Slug, c.Title, c.Icon, c.Sort)
	if err != nil {
		return c, mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return c, domain.ErrNotFound
	}
	return c, nil
}

func (r *Postgres) DeleteCategory(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

const productColumns = `p.id, p.category_id, p.name, p.subtitle, p.description, p.price, p.old_price,
	p.icon, p.image_url, p.gradient, p.badge, p.in_stock, p.is_active, p.sort,
	p.images, p.specs, p.brand, p.source`

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Subtitle, &p.Description, &p.Price, &p.OldPrice,
		&p.Icon, &p.ImageURL, &p.Gradient, &p.Badge, &p.InStock, &p.IsActive, &p.Sort,
		&p.Images, &p.Specs, &p.Brand, &p.Source)
	return p, err
}

// jsonSpecs keeps the column NOT NULL: nil specs are stored as [].
func jsonSpecs(s []domain.SpecGroup) []domain.SpecGroup {
	if s == nil {
		return []domain.SpecGroup{}
	}
	return s
}

func textArray(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func (r *Postgres) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, error) {
	var (
		where []string
		args  []any
	)
	if !f.IncludeHidden {
		where = append(where, "p.is_active")
	}
	if f.CategorySlug != "" {
		args = append(args, f.CategorySlug)
		where = append(where, fmt.Sprintf("p.category_id = (SELECT id FROM categories WHERE slug = $%d)", len(args)))
	}
	if f.Query != "" {
		args = append(args, "%"+escapeLike(f.Query)+"%")
		n := len(args)
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d OR p.subtitle ILIKE $%d)", n, n))
	}
	if len(f.IDs) > 0 {
		args = append(args, f.IDs)
		where = append(where, fmt.Sprintf("p.id = ANY($%d)", len(args)))
	}

	query := `SELECT ` + productColumns + ` FROM products p`
	if len(where) > 0 {
		query += ` WHERE ` + strings.Join(where, " AND ")
	}
	query += ` ORDER BY p.in_stock DESC, p.sort, p.id`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Postgres) GetProduct(ctx context.Context, id int64, includeHidden bool) (domain.Product, error) {
	query := `SELECT ` + productColumns + ` FROM products p WHERE p.id = $1`
	if !includeHidden {
		query += ` AND p.is_active`
	}
	p, err := scanProduct(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, err
}

func (r *Postgres) CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO products (category_id, name, subtitle, description, price, old_price, icon, image_url,
			gradient, badge, in_stock, is_active, sort, images, specs, brand, source)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		RETURNING id`,
		p.CategoryID, p.Name, p.Subtitle, p.Description, p.Price, p.OldPrice, p.Icon, p.ImageURL,
		p.Gradient, p.Badge, p.InStock, p.IsActive, p.Sort,
		textArray(p.Images), jsonSpecs(p.Specs), p.Brand, p.Source,
	).Scan(&p.ID)
	return p, mapErr(err)
}

func (r *Postgres) UpdateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE products SET category_id = $2, name = $3, subtitle = $4, description = $5, price = $6,
			old_price = $7, icon = $8, image_url = $9, gradient = $10, badge = $11, in_stock = $12,
			is_active = $13, sort = $14, images = $15, specs = $16, brand = $17, source = $18, updated_at = now()
		WHERE id = $1`,
		p.ID, p.CategoryID, p.Name, p.Subtitle, p.Description, p.Price, p.OldPrice, p.Icon, p.ImageURL,
		p.Gradient, p.Badge, p.InStock, p.IsActive, p.Sort,
		textArray(p.Images), jsonSpecs(p.Specs), p.Brand, p.Source)
	if err != nil {
		return p, mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return p, domain.ErrNotFound
	}
	return p, nil
}

func (r *Postgres) DeleteProduct(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// mapErr turns constraint violations into domain errors.
func mapErr(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23503": // foreign key
		if pgErr.TableName == "products" && strings.Contains(pgErr.ConstraintName, "category") {
			if strings.HasPrefix(pgErr.Message, "update or delete") {
				return fmt.Errorf("%w: в категории есть товары — сначала перенесите или удалите их", domain.ErrConflict)
			}
			return fmt.Errorf("%w: категория не найдена", domain.ErrInvalidInput)
		}
		return fmt.Errorf("%w: в категории есть товары — сначала перенесите или удалите их", domain.ErrConflict)
	case "23505": // unique
		if pgErr.ConstraintName == "products_source_idx" {
			return fmt.Errorf("%w: этот товар уже добавлен в каталог", domain.ErrConflict)
		}
		return fmt.Errorf("%w: категория с таким адресом уже есть", domain.ErrConflict)
	}
	return err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
