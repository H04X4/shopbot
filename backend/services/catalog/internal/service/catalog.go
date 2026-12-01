// Package service implements catalog use cases on top of a repository.
package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"shopbot/catalog/internal/domain"
)

type Repository interface {
	ListCategories(ctx context.Context, all bool) ([]domain.Category, error)
	CreateCategory(ctx context.Context, c domain.Category) (domain.Category, error)
	UpdateCategory(ctx context.Context, c domain.Category) (domain.Category, error)
	DeleteCategory(ctx context.Context, id int64) error

	ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, error)
	GetProduct(ctx context.Context, id int64, includeHidden bool) (domain.Product, error)
	CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error)
	UpdateProduct(ctx context.Context, p domain.Product) (domain.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

type Catalog struct {
	repo Repository
}

func New(repo Repository) *Catalog {
	return &Catalog{repo: repo}
}

// ---- shop ----

func (s *Catalog) Categories(ctx context.Context, all bool) ([]domain.Category, error) {
	return s.repo.ListCategories(ctx, all)
}

func (s *Catalog) Products(ctx context.Context, f domain.ProductFilter) ([]domain.Product, error) {
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > domain.MaxQueryLen {
		return nil, fmt.Errorf("%w: query is too long", domain.ErrInvalidInput)
	}
	if len(f.IDs) > domain.MaxIDs {
		return nil, fmt.Errorf("%w: too many ids", domain.ErrInvalidInput)
	}
	return s.repo.ListProducts(ctx, f)
}

func (s *Catalog) Product(ctx context.Context, id int64, includeHidden bool) (domain.Product, error) {
	if id <= 0 {
		return domain.Product{}, domain.ErrNotFound
	}
	return s.repo.GetProduct(ctx, id, includeHidden)
}

// ---- admin ----

func (s *Catalog) CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	if err := domain.NormalizeProduct(&p); err != nil {
		return p, err
	}
	return s.repo.CreateProduct(ctx, p)
}

func (s *Catalog) UpdateProduct(ctx context.Context, id int64, p domain.Product) (domain.Product, error) {
	p.ID = id
	if err := domain.NormalizeProduct(&p); err != nil {
		return p, err
	}
	return s.repo.UpdateProduct(ctx, p)
}

func (s *Catalog) DeleteProduct(ctx context.Context, id int64) error {
	return s.repo.DeleteProduct(ctx, id)
}

func (s *Catalog) CreateCategory(ctx context.Context, c domain.Category) (domain.Category, error) {
	if err := domain.NormalizeCategory(&c); err != nil {
		return c, err
	}
	return s.repo.CreateCategory(ctx, c)
}

func (s *Catalog) UpdateCategory(ctx context.Context, id int64, c domain.Category) (domain.Category, error) {
	c.ID = id
	if err := domain.NormalizeCategory(&c); err != nil {
		return c, err
	}
	return s.repo.UpdateCategory(ctx, c)
}

func (s *Catalog) DeleteCategory(ctx context.Context, id int64) error {
	return s.repo.DeleteCategory(ctx, id)
}
