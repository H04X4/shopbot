package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

// ListAll returns a page of orders of all customers for the admin panel.
func (s *Orders) ListAll(ctx context.Context, f domain.AdminFilter) (contracts.OrderPage, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 30
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	orders, total, err := s.repo.ListAll(ctx, f)
	if err != nil {
		return contracts.OrderPage{}, err
	}
	return contracts.OrderPage{Orders: orders, Total: total}, nil
}

// Stats returns sales figures for the dashboard; days sets the chart length.
func (s *Orders) Stats(ctx context.Context, days int) (contracts.Stats, error) {
	if days < 7 || days > 90 {
		days = 14
	}
	return s.repo.Stats(ctx, s.now(), s.opts.Location, days)
}

func (s *Orders) Settings(ctx context.Context) contracts.OrderSettings {
	return contracts.OrderSettings{PaymentMinutes: int(s.paymentTTL(ctx) / time.Minute)}
}

func (s *Orders) UpdateSettings(ctx context.Context, in contracts.OrderSettings) (contracts.OrderSettings, error) {
	if in.PaymentMinutes < 1 || in.PaymentMinutes > 24*60 {
		return contracts.OrderSettings{}, fmt.Errorf("%w: время на оплату — от 1 минуты до 24 часов", domain.ErrInvalidInput)
	}
	if err := s.repo.SetSetting(ctx, domain.SettingPaymentMinutes, strconv.Itoa(in.PaymentMinutes)); err != nil {
		return contracts.OrderSettings{}, err
	}
	return s.Settings(ctx), nil
}

// paymentTTL is the time a customer has to pay after receiving requisites.
func (s *Orders) paymentTTL(ctx context.Context) time.Duration {
	if v, ok, err := s.repo.Setting(ctx, domain.SettingPaymentMinutes); err == nil && ok {
		if m, err := strconv.Atoi(v); err == nil && m > 0 {
			return time.Duration(m) * time.Minute
		}
	}
	return s.opts.PaymentTTL
}
