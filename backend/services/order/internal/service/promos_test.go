package service

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

func TestPromoDiscountMath(t *testing.T) {
	pct := domain.Promo{Kind: contracts.PromoPercent, Value: 10, MaxDiscount: 100000}
	if d := domain.PromoDiscount(pct, 1299000); d != 100000 { // 10% = 1299 ₽, capped at 1000 ₽
		t.Fatalf("capped percent = %d", d)
	}
	pct.MaxDiscount = 0
	if d := domain.PromoDiscount(pct, 99950); d != 9900 { // 99.95 ₽ → rounded down to 99 ₽
		t.Fatalf("rounded percent = %d", d)
	}
	fixed := domain.Promo{Kind: contracts.PromoFixed, Value: 100000}
	if d := domain.PromoDiscount(fixed, 50000); d != 49900 { // never below 1 ₽
		t.Fatalf("fixed over total = %d", d)
	}
}

func TestFirstOrderPromoFlow(t *testing.T) {
	svc, _, _ := newTestService(t)
	svc.opts.MaxActiveOrders = 0
	ctx := context.Background()

	welcome, err := svc.CreatePromo(ctx, domain.Promo{
		Code: " welcome10 ", Kind: contracts.PromoPercent, Value: 10, FirstOrderOnly: true, PerCustomer: 1, IsActive: true,
	}, 1)
	if err != nil || welcome.Code != "WELCOME10" {
		t.Fatalf("create promo: %v %+v", err, welcome)
	}

	cart := []contracts.CreateOrderItem{{ProductID: 1, Quantity: 1}}
	check, err := svc.CheckPromo(ctx, contracts.PromoCheckRequest{Code: "welcome10", CustomerID: customer.ID, Items: cart})
	if err != nil || check.Discount != 129900 || check.Total != 1299000-129900 {
		t.Fatalf("check: %v %+v", err, check)
	}

	o, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: cart, PromoCode: "WELCOME10"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Subtotal != 1299000 || o.Discount != 129900 || o.Total != 1169100 || o.PromoCode != "WELCOME10" {
		t.Fatalf("order totals wrong: %+v", o)
	}

	// The same customer cannot use a first-order code again...
	if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: cart, PromoCode: "WELCOME10"}); !errors.Is(err, domain.ErrPromo) {
		t.Fatalf("second use must be rejected, got %v", err)
	}
	// ...until the first order is cancelled: the code comes back.
	if _, err := svc.Cancel(ctx, o.ID, contracts.CancelOrderRequest{Actor: contracts.ActorClient, ActorID: customer.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: cart, PromoCode: "WELCOME10"}); err != nil {
		t.Fatalf("code must be usable after cancel: %v", err)
	}
}

func TestPromoLimits(t *testing.T) {
	svc, _, _ := newTestService(t)
	svc.opts.MaxActiveOrders = 0
	ctx := context.Background()

	if _, err := svc.CreatePromo(ctx, domain.Promo{Code: "ONCE", Kind: contracts.PromoFixed, Value: 50000, MinOrder: 200000, MaxUses: 1, IsActive: true}, 1); err != nil {
		t.Fatal(err)
	}
	small := []contracts.CreateOrderItem{{ProductID: 2, Quantity: 1}} // 990 ₽
	if _, err := svc.CheckPromo(ctx, contracts.PromoCheckRequest{Code: "ONCE", CustomerID: customer.ID, Items: small}); !errors.Is(err, domain.ErrPromo) {
		t.Fatalf("min order must be enforced, got %v", err)
	}
	big := []contracts.CreateOrderItem{{ProductID: 1, Quantity: 1}}
	if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: customer, Items: big, PromoCode: "ONCE"}); err != nil {
		t.Fatal(err)
	}
	other := contracts.Customer{ID: 77}
	if _, err := svc.Create(ctx, contracts.CreateOrderRequest{Customer: other, Items: big, PromoCode: "ONCE"}); !errors.Is(err, domain.ErrPromoExhausted) {
		t.Fatalf("max uses must be enforced, got %v", err)
	}
	if _, err := svc.CheckPromo(ctx, contracts.PromoCheckRequest{Code: "NOPE", CustomerID: 77, Items: big}); !errors.Is(err, domain.ErrPromoNotFound) {
		t.Fatalf("unknown code: %v", err)
	}
}

func TestGeneratePromoBatch(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := context.Background()
	codes, err := svc.GeneratePromos(ctx, contracts.PromoBatchRequest{
		Count: 25, Prefix: "vip", Template: domain.Promo{Kind: contracts.PromoPercent, Value: 15, IsActive: true},
	}, 1)
	if err != nil || len(codes) != 25 {
		t.Fatalf("generate: %v %d", err, len(codes))
	}
	re := regexp.MustCompile(`^VIP-[A-HJ-NP-Z2-9]{8}$`)
	seen := map[string]bool{}
	for _, c := range codes {
		if !re.MatchString(c.Code) || seen[c.Code] || c.MaxUses != 1 || c.Batch == "" {
			t.Fatalf("bad code %+v", c)
		}
		seen[c.Code] = true
	}
	if _, err := svc.GeneratePromos(ctx, contracts.PromoBatchRequest{Count: 0}, 1); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("count 0 must be rejected, got %v", err)
	}
}
