package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"shopbot/pkg/contracts"
)

type Promo = contracts.Promo

// ErrPromo marks a promo code that cannot be applied; the message is shown
// to the customer as is.
var ErrPromo = errors.New("promo code rejected")

type PromoError struct{ Msg string }

func (e *PromoError) Error() string { return e.Msg }
func (e *PromoError) Unwrap() error { return ErrPromo }

func promoErr(format string, args ...any) error {
	return &PromoError{Msg: fmt.Sprintf(format, args...)}
}

var (
	ErrPromoNotFound  = &PromoError{Msg: "Такого промокода нет"}
	ErrPromoExhausted = &PromoError{Msg: "Промокод закончился"}
	ErrPromoUsedUp    = &PromoError{Msg: "Вы уже использовали этот промокод"}
	ErrPromoFirstOnly = &PromoError{Msg: "Промокод действует только на первый заказ"}
)

// PromoUse is checked and recorded in the same transaction as the order, so
// usage limits hold even under concurrent checkouts.
type PromoUse struct {
	PromoID        int64
	MaxUses        int
	PerCustomer    int
	FirstOrderOnly bool
	Discount       int64
}

var promoCodeRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{2,31}$`)

const (
	MaxPromoBatch = 500
	minTotal      = 100 // an order always costs at least 1 ₽
)

// NormalizePromoCode upper-cases and trims a code typed by a customer.
func NormalizePromoCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// NormalizePromo validates a promo coming from the admin panel.
func NormalizePromo(p *Promo) error {
	p.Code = NormalizePromoCode(p.Code)
	p.Title = strings.TrimSpace(p.Title)
	switch {
	case !promoCodeRe.MatchString(p.Code):
		return fmt.Errorf("%w: код — от 3 до 32 латинских букв, цифр или дефисов", ErrInvalidInput)
	case utf8.RuneCountInString(p.Title) > 80:
		return fmt.Errorf("%w: описание — до 80 символов", ErrInvalidInput)
	case p.MinOrder < 0 || p.MaxUses < 0 || p.PerCustomer < 0 || p.MaxDiscount < 0:
		return fmt.Errorf("%w: значения не могут быть отрицательными", ErrInvalidInput)
	case p.StartsAt != nil && p.ExpiresAt != nil && !p.ExpiresAt.After(*p.StartsAt):
		return fmt.Errorf("%w: дата окончания раньше даты начала", ErrInvalidInput)
	}
	switch p.Kind {
	case contracts.PromoPercent:
		if p.Value < 1 || p.Value > 99 {
			return fmt.Errorf("%w: скидка в процентах — от 1 до 99", ErrInvalidInput)
		}
	case contracts.PromoFixed:
		p.MaxDiscount = 0
		if p.Value < 100 || p.Value > 10_000_000_00 {
			return fmt.Errorf("%w: укажите сумму скидки", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: выберите тип скидки", ErrInvalidInput)
	}
	return nil
}

// CheckPromo validates time window, activity and minimal order sum.
func CheckPromo(p Promo, subtotal int64, now time.Time) error {
	switch {
	case !p.IsActive:
		return ErrPromoNotFound
	case p.StartsAt != nil && now.Before(*p.StartsAt):
		return promoErr("Промокод начнёт действовать %s", p.StartsAt.Format("02.01.2006"))
	case p.ExpiresAt != nil && !now.Before(*p.ExpiresAt):
		return promoErr("Срок действия промокода закончился")
	case subtotal < p.MinOrder:
		return promoErr("Промокод действует на заказ от %s ₽", rubles(p.MinOrder))
	}
	return nil
}

// PromoDiscount computes the discount in kopecks, rounded down to whole
// rubles, never leaving the order cheaper than 1 ₽.
func PromoDiscount(p Promo, subtotal int64) int64 {
	var d int64
	switch p.Kind {
	case contracts.PromoPercent:
		d = subtotal * p.Value / 100
		if p.MaxDiscount > 0 && d > p.MaxDiscount {
			d = p.MaxDiscount
		}
	case contracts.PromoFixed:
		d = p.Value
	}
	d = d / 100 * 100
	if d > subtotal-minTotal {
		d = max(0, subtotal-minTotal)
	}
	return d
}

// rubles formats kopecks as "30 000".
func rubles(kopecks int64) string {
	digits := fmt.Sprint(kopecks / 100)
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteRune('\u00a0')
		}
		b.WriteRune(r)
	}
	return b.String()
}

const promoAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewPromoCode returns a random code like "FIRST-7K2QX9AB".
func NewPromoCode(prefix string) string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	for i, b := range buf {
		buf[i] = promoAlphabet[int(b)&31]
	}
	prefix = NormalizePromoCode(prefix)
	if prefix != "" {
		return strings.TrimRight(prefix, "-") + "-" + string(buf)
	}
	return string(buf)
}
