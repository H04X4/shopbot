package domain

import (
	"regexp"
	"testing"

	"shopbot/pkg/contracts"
)

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to Status
		want     bool
	}{
		{contracts.StatusAwaitingRequisites, contracts.StatusAwaitingPayment, true},
		{contracts.StatusAwaitingRequisites, contracts.StatusPaid, false},
		{contracts.StatusAwaitingPayment, contracts.StatusPaymentReview, true},
		{contracts.StatusAwaitingPayment, contracts.StatusExpired, true},
		{contracts.StatusPaymentReview, contracts.StatusPaid, true},
		{contracts.StatusPaymentReview, contracts.StatusAwaitingPayment, true},
		{contracts.StatusPaid, contracts.StatusCompleted, true},
		{contracts.StatusCancelled, contracts.StatusAwaitingPayment, false},
		{contracts.StatusExpired, contracts.StatusPaymentReview, false},
		{contracts.StatusCompleted, contracts.StatusCancelled, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.want {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestNewCode(t *testing.T) {
	re := regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`)
	seen := map[string]bool{}
	for range 1000 {
		c := NewCode()
		if !re.MatchString(c) {
			t.Fatalf("bad code %q", c)
		}
		seen[c] = true
	}
	if len(seen) < 990 {
		t.Fatalf("codes are not random enough: %d unique of 1000", len(seen))
	}
}

func TestNewEventID(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if id := NewEventID(); !re.MatchString(id) {
		t.Fatalf("bad uuid %q", id)
	}
}
