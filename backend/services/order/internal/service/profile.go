package service

import (
	"context"
	"fmt"

	"shopbot/order/internal/domain"
	"shopbot/pkg/contracts"
)

// Profile returns the customer's delivery data and whether it is complete.
func (s *Orders) Profile(ctx context.Context, customerID int64) (contracts.Profile, error) {
	if customerID <= 0 {
		return contracts.Profile{}, fmt.Errorf("%w: customer is required", domain.ErrInvalidInput)
	}
	p, err := s.repo.Profile(ctx, customerID)
	if err != nil {
		return p, err
	}
	p.Complete = domain.DeliveryComplete(p.Delivery)
	return p, nil
}

// SaveProfile checks and stores delivery data typed by the customer.
func (s *Orders) SaveProfile(ctx context.Context, customerID int64, d contracts.Delivery) (contracts.Profile, error) {
	if customerID <= 0 {
		return contracts.Profile{}, fmt.Errorf("%w: customer is required", domain.ErrInvalidInput)
	}
	d, err := domain.NormalizeDelivery(d)
	if err != nil {
		return contracts.Profile{}, err
	}
	at, err := s.repo.SaveProfile(ctx, customerID, d)
	if err != nil {
		return contracts.Profile{}, err
	}
	s.log.Info("profile saved", "customer_id", customerID)
	return contracts.Profile{Delivery: d, Complete: true, UpdatedAt: &at}, nil
}
