// Package service implements the order use cases: checkout, requisites,
// receipts, payment review, cancellation and expiry.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

type Repository interface {
	Create(ctx context.Context, o *domain.Order, evt contracts.OrderEvent, use *domain.PromoUse) error
	Update(ctx context.Context, o domain.Order, from contracts.OrderStatus, change contracts.StatusChange, evt contracts.OrderEvent) error
	Get(ctx context.Context, id int64) (domain.Order, error)
	GetByCode(ctx context.Context, code string) (domain.Order, error)
	ListByCustomer(ctx context.Context, customerID int64, statuses []contracts.OrderStatus, limit int) ([]domain.Order, error)
	CountActive(ctx context.Context, customerID int64) (int, error)
	ListOverdue(ctx context.Context, now time.Time, limit int) ([]int64, error)

	ListAll(ctx context.Context, f domain.AdminFilter) ([]domain.Order, int, error)
	Stats(ctx context.Context, now time.Time, loc *time.Location, days int) (contracts.Stats, error)
	Setting(ctx context.Context, key string) (string, bool, error)
	SetSetting(ctx context.Context, key, value string) error

	ListPromos(ctx context.Context) (contracts.PromoList, error)
	PromosInBatch(ctx context.Context, batch string) ([]domain.Promo, error)
	PromoByCode(ctx context.Context, code string) (domain.Promo, error)
	PromoByID(ctx context.Context, id int64) (domain.Promo, error)
	CreatePromos(ctx context.Context, promos []domain.Promo, createdBy int64) ([]domain.Promo, error)
	UpdatePromo(ctx context.Context, p domain.Promo) error
	DeletePromo(ctx context.Context, id int64) error
	DeleteBatch(ctx context.Context, batch string) error
	ShopPromos(ctx context.Context, now time.Time) ([]domain.Promo, error)
	PromoUsage(ctx context.Context, promoID, customerID int64) (total, byCustomer int, err error)
	IsFirstOrder(ctx context.Context, customerID int64) (bool, error)

	Profile(ctx context.Context, customerID int64) (contracts.Profile, error)
	SaveProfile(ctx context.Context, customerID int64, d contracts.Delivery) (time.Time, error)
}

type Catalog interface {
	Products(ctx context.Context, ids []int64) (map[int64]contracts.Product, error)
}

type Options struct {
	PaymentTTL      time.Duration // default, can be overridden from the admin panel
	MaxActiveOrders int
	Currency        string
	Location        *time.Location // shop time zone for statistics
}

type Orders struct {
	log     *slog.Logger
	repo    Repository
	catalog Catalog
	opts    Options
	now     func() time.Time
}

func New(log *slog.Logger, repo Repository, catalog Catalog, opts Options) *Orders {
	if opts.Currency == "" {
		opts.Currency = "RUB"
	}
	if opts.Location == nil {
		opts.Location = time.UTC
	}
	return &Orders{log: log, repo: repo, catalog: catalog, opts: opts, now: time.Now}
}

// ProductUnavailableError names the product that cannot be ordered.
type ProductUnavailableError struct {
	ProductID int64
	Name      string
}

func (e *ProductUnavailableError) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("товар «%s» сейчас недоступен", e.Name)
	}
	return fmt.Sprintf("товар #%d не найден", e.ProductID)
}

func (e *ProductUnavailableError) Unwrap() error { return domain.ErrProductUnavailable }

// Create validates the cart, prices it using the catalog and stores the order.
func (s *Orders) Create(ctx context.Context, req contracts.CreateOrderRequest) (domain.Order, error) {
	if req.Customer.ID <= 0 {
		return domain.Order{}, fmt.Errorf("%w: customer is required", domain.ErrInvalidInput)
	}
	if len(req.Items) == 0 || len(req.Items) > domain.MaxItems {
		return domain.Order{}, fmt.Errorf("%w: cart must contain 1..%d items", domain.ErrInvalidInput, domain.MaxItems)
	}
	comment := strings.TrimSpace(req.Comment)
	if utf8.RuneCountInString(comment) > domain.MaxCommentLen {
		return domain.Order{}, fmt.Errorf("%w: comment is too long", domain.ErrInvalidInput)
	}

	active, err := s.repo.CountActive(ctx, req.Customer.ID)
	if err != nil {
		return domain.Order{}, err
	}
	if s.opts.MaxActiveOrders > 0 && active >= s.opts.MaxActiveOrders {
		return domain.Order{}, domain.ErrTooManyActive
	}

	// Delivery data is required; the order keeps its own copy.
	profile, err := s.repo.Profile(ctx, req.Customer.ID)
	if err != nil {
		return domain.Order{}, err
	}
	delivery, err := domain.NormalizeDelivery(profile.Delivery)
	if err != nil {
		return domain.Order{}, domain.ErrProfileRequired
	}

	lines, subtotal, err := s.priceCart(ctx, req.Items)
	if err != nil {
		return domain.Order{}, err
	}

	var use *domain.PromoUse
	discount, promoCode := int64(0), ""
	if code := domain.NormalizePromoCode(req.PromoCode); code != "" {
		promo, d, err := s.applyPromo(ctx, code, req.Customer.ID, subtotal)
		if err != nil {
			return domain.Order{}, err
		}
		discount, promoCode = d, promo.Code
		use = &domain.PromoUse{
			PromoID: promo.ID, MaxUses: promo.MaxUses, PerCustomer: promo.PerCustomer,
			FirstOrderOnly: promo.FirstOrderOnly, Discount: d,
		}
	}

	now := s.now()
	o := domain.Order{
		Customer:  req.Customer,
		Items:     lines,
		Subtotal:  subtotal,
		Discount:  discount,
		PromoCode: promoCode,
		Total:     subtotal - discount,
		Currency:  s.opts.Currency,
		Status:    contracts.StatusAwaitingRequisites,
		Comment:   comment,
		Delivery:  &delivery,
		CreatedAt: now,
		UpdatedAt: now,
		History: []contracts.StatusChange{{
			Status: contracts.StatusAwaitingRequisites, Actor: contracts.ActorClient, At: now,
		}},
	}
	for attempt := 0; attempt < domain.MaxCodeAttempts; attempt++ {
		o.Code = domain.NewCode()
		evt := contracts.OrderEvent{
			ID:         domain.NewEventID(),
			Type:       contracts.EventOrderCreated,
			OccurredAt: now,
			Actor:      contracts.ActorClient,
			ActorID:    req.Customer.ID,
		}
		err = s.repo.Create(ctx, &o, evt, use)
		if !errors.Is(err, domain.ErrDuplicateCode) {
			break
		}
	}
	if err != nil {
		return domain.Order{}, err
	}

	s.log.Info("order created", "order_id", o.ID, "code", o.Code, "customer_id", o.Customer.ID,
		"total", o.Total, "promo", o.PromoCode, "discount", o.Discount)
	return o, nil
}

// priceCart validates the cart and prices it with the catalog (prices from
// the client are never trusted).
func (s *Orders) priceCart(ctx context.Context, items []contracts.CreateOrderItem) ([]contracts.OrderItem, int64, error) {
	if len(items) == 0 || len(items) > domain.MaxItems {
		return nil, 0, fmt.Errorf("%w: cart must contain 1..%d items", domain.ErrInvalidInput, domain.MaxItems)
	}
	// Merge duplicate lines while keeping the original order of products.
	qty := map[int64]int{}
	var ids []int64
	for _, it := range items {
		if it.ProductID <= 0 || it.Quantity <= 0 {
			return nil, 0, fmt.Errorf("%w: bad cart line", domain.ErrInvalidInput)
		}
		if _, ok := qty[it.ProductID]; !ok {
			ids = append(ids, it.ProductID)
		}
		qty[it.ProductID] += it.Quantity
		if qty[it.ProductID] > domain.MaxQuantity {
			return nil, 0, fmt.Errorf("%w: max %d pcs per product", domain.ErrInvalidInput, domain.MaxQuantity)
		}
	}

	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("catalog: %w", err)
	}
	lines := make([]contracts.OrderItem, 0, len(ids))
	var subtotal int64
	for _, id := range ids {
		p, ok := products[id]
		if !ok || !p.InStock {
			return nil, 0, &ProductUnavailableError{ProductID: id, Name: p.Name}
		}
		line := contracts.OrderItem{
			ProductID: p.ID,
			Name:      p.Name,
			Icon:      p.Icon,
			ImageURL:  p.ImageURL,
			Gradient:  p.Gradient,
			Price:     p.Price,
			Quantity:  qty[id],
			Subtotal:  p.Price * int64(qty[id]),
		}
		lines = append(lines, line)
		subtotal += line.Subtotal
	}
	return lines, subtotal, nil
}

func (s *Orders) Get(ctx context.Context, id int64) (domain.Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *Orders) GetByCode(ctx context.Context, code string) (domain.Order, error) {
	return s.repo.GetByCode(ctx, strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(code), "#")))
}

func (s *Orders) ListByCustomer(ctx context.Context, customerID int64, statuses []contracts.OrderStatus, limit int) ([]domain.Order, error) {
	if customerID <= 0 {
		return nil, fmt.Errorf("%w: customer_id is required", domain.ErrInvalidInput)
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListByCustomer(ctx, customerID, statuses, limit)
}

// SendRequisites stores payment details and starts the payment timer.
func (s *Orders) SendRequisites(ctx context.Context, id int64, req contracts.SendRequisitesRequest) (domain.Order, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" || utf8.RuneCountInString(text) > domain.MaxRequisites {
		return domain.Order{}, fmt.Errorf("%w: requisites must be 1..%d characters", domain.ErrInvalidInput, domain.MaxRequisites)
	}
	if req.PaymentMinutes < 0 || req.PaymentMinutes > 24*60 {
		return domain.Order{}, fmt.Errorf("%w: время на оплату — от 1 минуты до 24 часов", domain.ErrInvalidInput)
	}
	ttl := s.paymentTTL(ctx)
	if req.PaymentMinutes > 0 {
		ttl = time.Duration(req.PaymentMinutes) * time.Minute
	}
	return s.transition(ctx, id, change{
		to:      contracts.StatusAwaitingPayment,
		event:   contracts.EventRequisitesSent,
		actor:   contracts.ActorAdmin,
		actorID: req.AdminID,
		mutate: func(o *domain.Order, now time.Time) error {
			deadline := now.Add(ttl)
			o.Requisites = text
			o.PaymentDeadline = &deadline
			return nil
		},
	})
}

// SubmitReceipt attaches the PDF receipt sent by the customer.
func (s *Orders) SubmitReceipt(ctx context.Context, id int64, req contracts.SubmitReceiptRequest) (domain.Order, error) {
	if strings.TrimSpace(req.FileID) == "" {
		return domain.Order{}, fmt.Errorf("%w: file_id is required", domain.ErrInvalidInput)
	}
	return s.transition(ctx, id, change{
		to:    contracts.StatusPaymentReview,
		event: contracts.EventReceiptSubmitted,
		actor: contracts.ActorClient,
		mutate: func(o *domain.Order, now time.Time) error {
			if req.CustomerID != 0 && o.Customer.ID != req.CustomerID {
				return domain.ErrForbidden
			}
			if o.PaymentDeadline != nil && now.After(*o.PaymentDeadline) {
				return domain.ErrPaymentExpired
			}
			o.Receipt = &contracts.Receipt{FileID: req.FileID, FileName: req.FileName, SubmittedAt: now}
			return nil
		},
	})
}

// Approve confirms the payment: the order is paid and goes to work.
func (s *Orders) Approve(ctx context.Context, id int64, req contracts.AdminActionRequest) (domain.Order, error) {
	return s.transition(ctx, id, change{
		to:      contracts.StatusPaid,
		event:   contracts.EventPaymentApproved,
		actor:   contracts.ActorAdmin,
		actorID: req.AdminID,
		mutate: func(o *domain.Order, _ time.Time) error {
			o.PaymentDeadline = nil
			return nil
		},
	})
}

// Reject sends the order back to "awaiting payment" with a fresh timer so the
// customer can upload a correct receipt.
func (s *Orders) Reject(ctx context.Context, id int64, req contracts.AdminActionRequest) (domain.Order, error) {
	reason, err := cleanReason(req.Reason)
	if err != nil {
		return domain.Order{}, err
	}
	return s.transition(ctx, id, change{
		from:    contracts.StatusPaymentReview,
		to:      contracts.StatusAwaitingPayment,
		event:   contracts.EventPaymentRejected,
		actor:   contracts.ActorAdmin,
		actorID: req.AdminID,
		note:    reason,
		mutate: func(o *domain.Order, now time.Time) error {
			deadline := now.Add(s.paymentTTL(ctx))
			o.PaymentDeadline = &deadline
			o.Receipt = nil
			return nil
		},
	})
}

// Complete marks a paid order as fulfilled.
func (s *Orders) Complete(ctx context.Context, id int64, req contracts.AdminActionRequest) (domain.Order, error) {
	return s.transition(ctx, id, change{
		to:      contracts.StatusCompleted,
		event:   contracts.EventOrderCompleted,
		actor:   contracts.ActorAdmin,
		actorID: req.AdminID,
	})
}

// Cancel cancels an order on behalf of the customer or an admin.
func (s *Orders) Cancel(ctx context.Context, id int64, req contracts.CancelOrderRequest) (domain.Order, error) {
	reason, err := cleanReason(req.Reason)
	if err != nil {
		return domain.Order{}, err
	}
	if req.Actor != contracts.ActorClient && req.Actor != contracts.ActorAdmin {
		return domain.Order{}, fmt.Errorf("%w: unknown actor", domain.ErrInvalidInput)
	}
	return s.transition(ctx, id, change{
		to:      contracts.StatusCancelled,
		event:   contracts.EventOrderCancelled,
		actor:   req.Actor,
		actorID: req.ActorID,
		note:    reason,
		mutate: func(o *domain.Order, _ time.Time) error {
			if req.Actor == contracts.ActorClient {
				if o.Customer.ID != req.ActorID {
					return domain.ErrForbidden
				}
				if !domain.ClientCanCancel(o.Status) {
					return domain.ErrInvalidTransition
				}
			}
			o.CancelReason = reason
			o.PaymentDeadline = nil
			return nil
		},
	})
}

// ExpireOverdue cancels orders that were not paid in time. It returns the
// number of expired orders.
func (s *Orders) ExpireOverdue(ctx context.Context) (int, error) {
	ids, err := s.repo.ListOverdue(ctx, s.now(), 100)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		_, err := s.transition(ctx, id, change{
			from:  contracts.StatusAwaitingPayment,
			to:    contracts.StatusExpired,
			event: contracts.EventOrderExpired,
			actor: contracts.ActorSystem,
			note:  "время на оплату истекло",
			mutate: func(o *domain.Order, now time.Time) error {
				if o.PaymentDeadline == nil || now.Before(*o.PaymentDeadline) {
					return domain.ErrConflict // requisites were re-sent meanwhile
				}
				o.PaymentDeadline = nil
				return nil
			},
		})
		switch {
		case err == nil:
			n++
		case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
			// the order moved on in the meantime: nothing to do
		default:
			s.log.Error("expire order", "order_id", id, "err", err)
		}
	}
	return n, nil
}

type change struct {
	from    contracts.OrderStatus // optional: required current status
	to      contracts.OrderStatus
	event   contracts.OrderEventType
	actor   contracts.Actor
	actorID int64
	note    string
	mutate  func(o *domain.Order, now time.Time) error
}

func (s *Orders) transition(ctx context.Context, id int64, c change) (domain.Order, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	from := o.Status
	if (c.from != "" && from != c.from) || !domain.CanTransition(from, c.to) {
		return domain.Order{}, fmt.Errorf("%w: %s → %s", domain.ErrInvalidTransition, from, c.to)
	}

	now := s.now()
	if c.mutate != nil {
		if err := c.mutate(&o, now); err != nil {
			return domain.Order{}, err
		}
	}
	o.Status = c.to
	o.UpdatedAt = now

	sc := contracts.StatusChange{Status: c.to, Actor: c.actor, Note: c.note, At: now}
	o.History = append(o.History, sc)

	evt := contracts.OrderEvent{
		ID:         domain.NewEventID(),
		Type:       c.event,
		OccurredAt: now,
		Actor:      c.actor,
		ActorID:    c.actorID,
		Reason:     c.note,
		Order:      o,
	}
	if err := s.repo.Update(ctx, o, from, sc, evt); err != nil {
		return domain.Order{}, err
	}

	s.log.Info("order status changed", "order_id", o.ID, "code", o.Code, "from", from, "to", c.to, "actor", c.actor)
	return o, nil
}

func cleanReason(raw string) (string, error) {
	reason := strings.TrimSpace(raw)
	if utf8.RuneCountInString(reason) > domain.MaxReasonLen {
		return "", fmt.Errorf("%w: reason is too long", domain.ErrInvalidInput)
	}
	return reason, nil
}

// ParseStatuses parses a comma separated status filter.
func ParseStatuses(raw string) []contracts.OrderStatus {
	if raw == "" {
		return nil
	}
	var out []contracts.OrderStatus
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, contracts.OrderStatus(p))
		}
	}
	return out
}
