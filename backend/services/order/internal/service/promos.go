package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

// applyPromo checks a code for the customer's cart and returns the discount.
// The final check against usage limits happens again when the order is stored.
func (s *Orders) applyPromo(ctx context.Context, code string, customerID, subtotal int64) (domain.Promo, int64, error) {
	p, err := s.repo.PromoByCode(ctx, code)
	if err != nil {
		return p, 0, err
	}
	if err := domain.CheckPromo(p, subtotal, s.now()); err != nil {
		return p, 0, err
	}
	total, byCustomer, err := s.repo.PromoUsage(ctx, p.ID, customerID)
	if err != nil {
		return p, 0, err
	}
	switch {
	case p.MaxUses > 0 && total >= p.MaxUses:
		return p, 0, domain.ErrPromoExhausted
	case p.PerCustomer > 0 && byCustomer >= p.PerCustomer:
		return p, 0, domain.ErrPromoUsedUp
	}
	if p.FirstOrderOnly {
		first, err := s.repo.IsFirstOrder(ctx, customerID)
		if err != nil {
			return p, 0, err
		}
		if !first {
			return p, 0, domain.ErrPromoFirstOnly
		}
	}
	d := domain.PromoDiscount(p, subtotal)
	if d <= 0 {
		return p, 0, &domain.PromoError{Msg: "Для этого заказа скидка по промокоду не положена"}
	}
	return p, d, nil
}

// CheckPromo prices the cart with the promo applied (for the cart screen).
func (s *Orders) CheckPromo(ctx context.Context, req contracts.PromoCheckRequest) (contracts.PromoCheck, error) {
	code := domain.NormalizePromoCode(req.Code)
	if code == "" {
		return contracts.PromoCheck{}, domain.ErrPromoNotFound
	}
	if req.CustomerID <= 0 {
		return contracts.PromoCheck{}, fmt.Errorf("%w: customer is required", domain.ErrInvalidInput)
	}
	_, subtotal, err := s.priceCart(ctx, req.Items)
	if err != nil {
		return contracts.PromoCheck{}, err
	}
	p, d, err := s.applyPromo(ctx, code, req.CustomerID, subtotal)
	if err != nil {
		return contracts.PromoCheck{}, err
	}
	return contracts.PromoCheck{
		Code: p.Code, Title: p.Title, Kind: p.Kind, Value: p.Value,
		Subtotal: subtotal, Discount: d, Total: subtotal - d,
	}, nil
}

// Offers returns promos shown in the shop that this customer can still use.
func (s *Orders) Offers(ctx context.Context, customerID int64) ([]contracts.PromoOffer, error) {
	promos, err := s.repo.ShopPromos(ctx, s.now())
	if err != nil {
		return nil, err
	}
	first := true
	if customerID > 0 {
		if first, err = s.repo.IsFirstOrder(ctx, customerID); err != nil {
			return nil, err
		}
	}
	out := []contracts.PromoOffer{}
	for _, p := range promos {
		if p.FirstOrderOnly && !first {
			continue
		}
		if p.MaxUses > 0 && p.Uses >= p.MaxUses {
			continue
		}
		if customerID > 0 && p.PerCustomer > 0 {
			_, mine, err := s.repo.PromoUsage(ctx, p.ID, customerID)
			if err != nil {
				return nil, err
			}
			if mine >= p.PerCustomer {
				continue
			}
		}
		out = append(out, contracts.PromoOffer{
			Code: p.Code, Title: p.Title, Kind: p.Kind, Value: p.Value,
			MinOrder: p.MinOrder, FirstOrderOnly: p.FirstOrderOnly, ExpiresAt: p.ExpiresAt,
		})
	}
	return out, nil
}

// ---- admin ----

func (s *Orders) ListPromos(ctx context.Context) (contracts.PromoList, error) {
	return s.repo.ListPromos(ctx)
}

func (s *Orders) PromosInBatch(ctx context.Context, batch string) ([]domain.Promo, error) {
	return s.repo.PromosInBatch(ctx, batch)
}

func (s *Orders) GetPromo(ctx context.Context, id int64) (domain.Promo, error) {
	return s.repo.PromoByID(ctx, id)
}

// CreatePromo creates one code; an empty code gets a random one.
func (s *Orders) CreatePromo(ctx context.Context, p domain.Promo, adminID int64) (domain.Promo, error) {
	if strings.TrimSpace(p.Code) == "" {
		p.Code = domain.NewPromoCode("")
	}
	p.Batch = ""
	if err := domain.NormalizePromo(&p); err != nil {
		return p, err
	}
	created, err := s.repo.CreatePromos(ctx, []domain.Promo{p}, adminID)
	if err != nil {
		return p, err
	}
	s.log.Info("promo created", "code", p.Code, "admin_id", adminID)
	return created[0], nil
}

// GeneratePromos creates a batch of unique one-time codes from a template.
func (s *Orders) GeneratePromos(ctx context.Context, req contracts.PromoBatchRequest, adminID int64) ([]domain.Promo, error) {
	if req.Count < 1 || req.Count > domain.MaxPromoBatch {
		return nil, fmt.Errorf("%w: можно создать от 1 до %d кодов за раз", domain.ErrInvalidInput, domain.MaxPromoBatch)
	}
	prefix := domain.NormalizePromoCode(req.Prefix)
	if len(prefix) > 12 {
		return nil, fmt.Errorf("%w: префикс — до 12 символов", domain.ErrInvalidInput)
	}
	batch := strings.TrimSpace(req.Batch)
	if batch == "" {
		batch = fmt.Sprintf("%s %s", strings.TrimRight(prefix, "-"), s.now().Format("02.01 15:04"))
		batch = strings.TrimSpace(batch)
	}

	t := req.Template
	t.MaxUses, t.PerCustomer, t.Batch = 1, 1, batch // one-time codes
	t.Code = domain.NewPromoCode(prefix)
	if err := domain.NormalizePromo(&t); err != nil {
		return nil, err
	}

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		seen := map[string]bool{}
		promos := make([]domain.Promo, 0, req.Count)
		for len(promos) < req.Count {
			p := t
			p.Code = domain.NewPromoCode(prefix)
			if seen[p.Code] {
				continue
			}
			seen[p.Code] = true
			promos = append(promos, p)
		}
		var created []domain.Promo
		created, err = s.repo.CreatePromos(ctx, promos, adminID)
		if err == nil {
			s.log.Info("promo batch generated", "batch", batch, "count", len(created), "admin_id", adminID)
			return created, nil
		}
		if !errors.Is(err, domain.ErrConflict) { // a code collided: try once more
			return nil, err
		}
	}
	return nil, err
}

func (s *Orders) UpdatePromo(ctx context.Context, id int64, p domain.Promo) (domain.Promo, error) {
	cur, err := s.repo.PromoByID(ctx, id)
	if err != nil {
		return p, err
	}
	p.ID, p.Batch = id, cur.Batch
	if cur.Batch != "" { // one-time codes stay one-time
		p.MaxUses, p.PerCustomer = 1, 1
	}
	if err := domain.NormalizePromo(&p); err != nil {
		return p, err
	}
	if err := s.repo.UpdatePromo(ctx, p); err != nil {
		return p, err
	}
	return s.repo.PromoByID(ctx, id)
}

func (s *Orders) DeletePromo(ctx context.Context, id int64) error {
	return s.repo.DeletePromo(ctx, id)
}

func (s *Orders) DeleteBatch(ctx context.Context, batch string) error {
	if strings.TrimSpace(batch) == "" {
		return domain.ErrNotFound
	}
	return s.repo.DeleteBatch(ctx, batch)
}
