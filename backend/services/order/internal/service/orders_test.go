package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

type redemption struct {
	orderID, promoID, customerID int64
	released                     bool
}

type memRepo struct {
	settings    map[string]string
	promos      map[int64]domain.Promo
	redemptions []redemption
	orders      map[int64]domain.Order
	events      []contracts.OrderEvent
	profiles    map[int64]contracts.Delivery
	nextID      int64
}

var testDelivery = contracts.Delivery{FullName: "Иванов Иван", Phone: "+79991234567", City: "Москва", Address: "ул. Ленина, 1"}

func newMemRepo() *memRepo {
	return &memRepo{
		orders: map[int64]domain.Order{}, settings: map[string]string{}, promos: map[int64]domain.Promo{},
		profiles: map[int64]contracts.Delivery{42: testDelivery, 77: testDelivery},
	}
}

func (r *memRepo) Profile(_ context.Context, customerID int64) (contracts.Profile, error) {
	return contracts.Profile{Delivery: r.profiles[customerID]}, nil
}

func (r *memRepo) SaveProfile(_ context.Context, customerID int64, d contracts.Delivery) (time.Time, error) {
	r.profiles[customerID] = d
	return time.Now(), nil
}

func (r *memRepo) Create(ctx context.Context, o *domain.Order, evt contracts.OrderEvent, use *domain.PromoUse) error {
	if use != nil {
		total, mine, _ := r.PromoUsage(ctx, use.PromoID, o.Customer.ID)
		first, _ := r.IsFirstOrder(ctx, o.Customer.ID)
		switch {
		case use.MaxUses > 0 && total >= use.MaxUses:
			return domain.ErrPromoExhausted
		case use.PerCustomer > 0 && mine >= use.PerCustomer:
			return domain.ErrPromoUsedUp
		case use.FirstOrderOnly && !first:
			return domain.ErrPromoFirstOnly
		}
	}
	r.nextID++
	if use != nil {
		r.redemptions = append(r.redemptions, redemption{orderID: r.nextID, promoID: use.PromoID, customerID: o.Customer.ID})
	}
	o.ID = r.nextID
	r.orders[o.ID] = *o
	evt.Order = *o
	r.events = append(r.events, evt)
	return nil
}

func (r *memRepo) Update(_ context.Context, o domain.Order, from contracts.OrderStatus, _ contracts.StatusChange, evt contracts.OrderEvent) error {
	if r.orders[o.ID].Status != from {
		return domain.ErrConflict
	}
	r.orders[o.ID] = o
	if o.Status == contracts.StatusCancelled || o.Status == contracts.StatusExpired {
		for i := range r.redemptions {
			if r.redemptions[i].orderID == o.ID {
				r.redemptions[i].released = true
			}
		}
	}
	r.events = append(r.events, evt)
	return nil
}

func (r *memRepo) Get(_ context.Context, id int64) (domain.Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return domain.Order{}, domain.ErrNotFound
	}
	return o, nil
}

func (r *memRepo) GetByCode(context.Context, string) (domain.Order, error) {
	return domain.Order{}, domain.ErrNotFound
}

func (r *memRepo) ListByCustomer(context.Context, int64, []contracts.OrderStatus, int) ([]domain.Order, error) {
	return nil, nil
}

func (r *memRepo) CountActive(_ context.Context, customerID int64) (int, error) {
	n := 0
	for _, o := range r.orders {
		if o.Customer.ID == customerID && !o.Status.IsFinal() {
			n++
		}
	}
	return n, nil
}

func (r *memRepo) ListOverdue(_ context.Context, now time.Time, _ int) ([]int64, error) {
	var ids []int64
	for id, o := range r.orders {
		if o.Status == contracts.StatusAwaitingPayment && o.PaymentDeadline != nil && o.PaymentDeadline.Before(now) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (r *memRepo) ListAll(context.Context, domain.AdminFilter) ([]domain.Order, int, error) {
	return nil, 0, nil
}

func (r *memRepo) Stats(context.Context, time.Time, *time.Location, int) (contracts.Stats, error) {
	return contracts.Stats{}, nil
}

func (r *memRepo) Setting(_ context.Context, key string) (string, bool, error) {
	v, ok := r.settings[key]
	return v, ok, nil
}

func (r *memRepo) SetSetting(_ context.Context, key, value string) error {
	r.settings[key] = value
	return nil
}

func (r *memRepo) ListPromos(context.Context) (contracts.PromoList, error) {
	return contracts.PromoList{}, nil
}
func (r *memRepo) PromosInBatch(_ context.Context, batch string) ([]domain.Promo, error) {
	var out []domain.Promo
	for _, p := range r.promos {
		if p.Batch == batch {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *memRepo) PromoByCode(_ context.Context, code string) (domain.Promo, error) {
	for _, p := range r.promos {
		if p.Code == code {
			return p, nil
		}
	}
	return domain.Promo{}, domain.ErrPromoNotFound
}
func (r *memRepo) PromoByID(_ context.Context, id int64) (domain.Promo, error) {
	if p, ok := r.promos[id]; ok {
		return p, nil
	}
	return domain.Promo{}, domain.ErrNotFound
}
func (r *memRepo) CreatePromos(_ context.Context, promos []domain.Promo, _ int64) ([]domain.Promo, error) {
	for i := range promos {
		if _, err := r.PromoByCode(context.Background(), promos[i].Code); err == nil {
			return nil, domain.ErrConflict
		}
		promos[i].ID = int64(len(r.promos) + 1)
		r.promos[promos[i].ID] = promos[i]
	}
	return promos, nil
}
func (r *memRepo) UpdatePromo(_ context.Context, p domain.Promo) error {
	r.promos[p.ID] = p
	return nil
}
func (r *memRepo) DeletePromo(_ context.Context, id int64) error { delete(r.promos, id); return nil }
func (r *memRepo) DeleteBatch(context.Context, string) error     { return nil }
func (r *memRepo) ShopPromos(context.Context, time.Time) ([]domain.Promo, error) {
	return nil, nil
}
func (r *memRepo) PromoUsage(_ context.Context, promoID, customerID int64) (int, int, error) {
	total, mine := 0, 0
	for _, x := range r.redemptions {
		if x.promoID == promoID && !x.released {
			total++
			if x.customerID == customerID {
				mine++
			}
		}
	}
	return total, mine, nil
}
func (r *memRepo) IsFirstOrder(_ context.Context, customerID int64) (bool, error) {
	for _, o := range r.orders {
		if o.Customer.ID == customerID && o.Status != contracts.StatusCancelled && o.Status != contracts.StatusExpired {
			return false, nil
		}
	}
	return true, nil
}

type fakeCatalog map[int64]contracts.Product

func (c fakeCatalog) Products(_ context.Context, ids []int64) (map[int64]contracts.Product, error) {
	out := map[int64]contracts.Product{}
	for _, id := range ids {
		if p, ok := c[id]; ok {
			out[id] = p
		}
	}
	return out, nil
}

func newTestService(t *testing.T) (*Orders, *memRepo, *time.Time) {
	t.Helper()
	repo := newMemRepo()
	catalog := fakeCatalog{
		1: {ID: 1, Name: "Наушники", Price: 1299000, InStock: true},
		2: {ID: 2, Name: "Кабель", Price: 99000, InStock: true},
		3: {ID: 3, Name: "Кофемолка", Price: 679000, InStock: false},
	}
	svc := New(slog.New(slog.NewTextHandler(io.Discard, nil)), repo, catalog, Options{PaymentTTL: 15 * time.Minute, MaxActiveOrders: 2})
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	return svc, repo, &now
}

var customer = contracts.Customer{ID: 42, Username: "buyer"}

func TestCreatePricesFromCatalogAndMergesLines(t *testing.T) {
	svc, repo, _ := newTestService(t)
	o, err := svc.Create(context.Background(), contracts.CreateOrderRequest{
		Customer: customer,
		Items:    []contracts.CreateOrderItem{{ProductID: 1, Quantity: 1}, {ProductID: 2, Quantity: 2}, {ProductID: 1, Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Items) != 2 || o.Items[0].Quantity != 2 {
		t.Fatalf("lines were not merged: %+v", o.Items)
	}
	if want := int64(2*1299000 + 2*99000); o.Total != want {
		t.Fatalf("total = %d, want %d", o.Total, want)
	}
	if o.Status != contracts.StatusAwaitingRequisites || len(o.Code) != 6 {
		t.Fatalf("unexpected order %+v", o)
	}
	if len(repo.events) != 1 || repo.events[0].Type != contracts.EventOrderCreated {
		t.Fatalf("created event missing: %+v", repo.events)
	}
}

func TestCreateRejectsOutOfStockAndSpam(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := context.Background()

	_, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 3, Quantity: 1}}})
	if !errors.Is(err, domain.ErrProductUnavailable) {
		t.Fatalf("want ErrProductUnavailable, got %v", err)
	}

	for range 2 {
		if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}}); err != nil {
			t.Fatal(err)
		}
	}
	_, err = svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}})
	if !errors.Is(err, domain.ErrTooManyActive) {
		t.Fatalf("want ErrTooManyActive, got %v", err)
	}
}

func TestHappyPath(t *testing.T) {
	svc, repo, now := newTestService(t)
	ctx := context.Background()

	o, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 1, Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}

	o, err = svc.SendRequisites(ctx, o.ID, contracts.SendRequisitesRequest{Text: "Карта 2200 0000 0000 0000", AdminID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != contracts.StatusAwaitingPayment || o.PaymentDeadline == nil || !o.PaymentDeadline.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("requisites not applied: %+v", o)
	}

	if _, err := svc.SubmitReceipt(ctx, o.ID, contracts.SubmitReceiptRequest{CustomerID: 999, FileID: "f"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("foreign customer must not attach receipts, got %v", err)
	}
	o, err = svc.SubmitReceipt(ctx, o.ID, contracts.SubmitReceiptRequest{CustomerID: customer.ID, FileID: "file-1", FileName: "check.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != contracts.StatusPaymentReview || o.Receipt == nil {
		t.Fatalf("receipt not applied: %+v", o)
	}

	if _, err := svc.Cancel(ctx, o.ID, contracts.CancelOrderRequest{Actor: contracts.ActorClient, ActorID: customer.ID}); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("client must not cancel during review, got %v", err)
	}

	o, err = svc.Reject(ctx, o.ID, contracts.AdminActionRequest{AdminID: 1, Reason: "сумма не совпадает"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != contracts.StatusAwaitingPayment || o.Receipt != nil {
		t.Fatalf("reject must return to awaiting payment: %+v", o)
	}

	if _, err := svc.SubmitReceipt(ctx, o.ID, contracts.SubmitReceiptRequest{CustomerID: customer.ID, FileID: "file-2"}); err != nil {
		t.Fatal(err)
	}
	o, err = svc.Approve(ctx, o.ID, contracts.AdminActionRequest{AdminID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != contracts.StatusPaid {
		t.Fatalf("want paid, got %s", o.Status)
	}
	if _, err := svc.Complete(ctx, o.ID, contracts.AdminActionRequest{AdminID: 1}); err != nil {
		t.Fatal(err)
	}

	var types []contracts.OrderEventType
	for _, e := range repo.events {
		types = append(types, e.Type)
	}
	want := []contracts.OrderEventType{
		contracts.EventOrderCreated, contracts.EventRequisitesSent, contracts.EventReceiptSubmitted,
		contracts.EventPaymentRejected, contracts.EventReceiptSubmitted, contracts.EventPaymentApproved,
		contracts.EventOrderCompleted,
	}
	if len(types) != len(want) {
		t.Fatalf("events = %v, want %v", types, want)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("events = %v, want %v", types, want)
		}
	}
}

func TestExpiry(t *testing.T) {
	svc, _, now := newTestService(t)
	ctx := context.Background()

	o, _ := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}})
	o, _ = svc.SendRequisites(ctx, o.ID, contracts.SendRequisitesRequest{Text: "реквизиты"})

	*now = now.Add(16 * time.Minute)
	if _, err := svc.SubmitReceipt(ctx, o.ID, contracts.SubmitReceiptRequest{CustomerID: customer.ID, FileID: "late"}); !errors.Is(err, domain.ErrPaymentExpired) {
		t.Fatalf("late receipt must be rejected, got %v", err)
	}

	n, err := svc.ExpireOverdue(ctx)
	if err != nil || n != 1 {
		t.Fatalf("ExpireOverdue = %d, %v", n, err)
	}
	got, _ := svc.Get(ctx, o.ID)
	if got.Status != contracts.StatusExpired {
		t.Fatalf("want expired, got %s", got.Status)
	}
}

func TestPaymentTimeFromSettings(t *testing.T) {
	svc, _, now := newTestService(t)
	ctx := context.Background()
	if got := svc.Settings(ctx).PaymentMinutes; got != 15 {
		t.Fatalf("default payment minutes = %d, want 15", got)
	}
	if _, err := svc.UpdateSettings(ctx, contracts.OrderSettings{PaymentMinutes: 0}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("zero minutes must be rejected, got %v", err)
	}
	if _, err := svc.UpdateSettings(ctx, contracts.OrderSettings{PaymentMinutes: 30}); err != nil {
		t.Fatal(err)
	}
	o, _ := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}})
	o, err := svc.SendRequisites(ctx, o.ID, contracts.SendRequisitesRequest{Text: "реквизиты"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.PaymentDeadline.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("deadline = %v, want +30m", o.PaymentDeadline)
	}
}

func TestRequisitesWithChosenPaymentTime(t *testing.T) {
	svc, _, now := newTestService(t)
	ctx := context.Background()
	o, _ := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}})
	o, err := svc.SendRequisites(ctx, o.ID, contracts.SendRequisitesRequest{Text: "реквизиты", PaymentMinutes: 30})
	if err != nil {
		t.Fatal(err)
	}
	if !o.PaymentDeadline.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("deadline = %v, want +30m", o.PaymentDeadline)
	}
	if _, err := svc.SendRequisites(ctx, o.ID, contracts.SendRequisitesRequest{Text: "x", PaymentMinutes: 5000}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("too long payment time must be rejected, got %v", err)
	}
}

func TestClientCancelOwnOrderOnly(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := context.Background()
	o, _ := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}})

	if _, err := svc.Cancel(ctx, o.ID, contracts.CancelOrderRequest{Actor: contracts.ActorClient, ActorID: 7}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("want forbidden, got %v", err)
	}
	o, err := svc.Cancel(ctx, o.ID, contracts.CancelOrderRequest{Actor: contracts.ActorClient, ActorID: customer.ID})
	if err != nil || o.Status != contracts.StatusCancelled {
		t.Fatalf("cancel failed: %v %s", err, o.Status)
	}
}

func TestCreateRequiresDeliveryData(t *testing.T) {
	svc, repo, _ := newTestService(t)
	ctx := context.Background()
	newcomer := contracts.Customer{ID: 5}
	items := []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}}
	if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: newcomer, Items: items}); !errors.Is(err, domain.ErrProfileRequired) {
		t.Fatalf("want ErrProfileRequired, got %v", err)
	}

	p, err := svc.SaveProfile(ctx, newcomer.ID, contracts.Delivery{
		FullName: " Петрова  Анна ", Phone: "8 (912) 345-67-89", City: "Казань", Address: "ул. Баумана, 5", Apartment: "12",
	})
	if err != nil || !p.Complete || p.Phone != "+79123456789" || p.FullName != "Петрова Анна" {
		t.Fatalf("profile not normalized: %+v %v", p, err)
	}
	o, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: newcomer, Items: items})
	if err != nil {
		t.Fatal(err)
	}
	if o.Delivery == nil || o.Delivery.City != "Казань" || repo.events[len(repo.events)-1].Order.Delivery == nil {
		t.Fatalf("delivery not copied into the order: %+v", o.Delivery)
	}

	// Editing the profile later does not change the placed order.
	repo.profiles[newcomer.ID] = contracts.Delivery{FullName: "Другой Человек", Phone: "+79990000000", City: "Сочи", Address: "ул. Морская, 2"}
	if got, _ := repo.Get(ctx, o.ID); got.Delivery.City != "Казань" {
		t.Fatalf("order delivery changed with the profile: %+v", got.Delivery)
	}
}
