// Package domain holds the order state machine and its invariants.
package domain

import (
	"crypto/rand"
	"errors"
	"fmt"

	"shopbot/pkg/contracts"
)

type (
	Order  = contracts.Order
	Status = contracts.OrderStatus
)

var (
	ErrNotFound           = errors.New("order not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidTransition  = errors.New("invalid status transition")
	ErrConflict           = errors.New("order was changed concurrently")
	ErrProductUnavailable = errors.New("product unavailable")
	ErrTooManyActive      = errors.New("too many active orders")
	ErrForbidden          = errors.New("forbidden")
	ErrPaymentExpired     = errors.New("payment time is over")
	ErrDuplicateCode      = errors.New("duplicate order code")
)

// transitions lists every allowed status change.
var transitions = map[Status][]Status{
	contracts.StatusAwaitingRequisites: {
		contracts.StatusAwaitingPayment,
		contracts.StatusCancelled,
	},
	contracts.StatusAwaitingPayment: {
		contracts.StatusAwaitingPayment, // admin re-sends / corrects requisites
		contracts.StatusPaymentReview,
		contracts.StatusCancelled,
		contracts.StatusExpired,
	},
	contracts.StatusPaymentReview: {
		contracts.StatusPaid,
		contracts.StatusAwaitingPayment, // receipt rejected, client may send a new one
		contracts.StatusCancelled,
	},
	contracts.StatusPaid: {
		contracts.StatusCompleted,
		contracts.StatusCancelled,
	},
}

// CanTransition reports whether an order may move from one status to another.
func CanTransition(from, to Status) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// ClientCanCancel reports whether the customer may cancel the order himself:
// only until the payment is sent for review.
func ClientCanCancel(s Status) bool {
	return s == contracts.StatusAwaitingRequisites || s == contracts.StatusAwaitingPayment
}

// AdminFilter narrows the admin order list.
type AdminFilter struct {
	Statuses []Status
	Query    string // order code, @username, name or customer id
	Limit    int
	Offset   int
}

// SettingPaymentMinutes overrides PAYMENT_TTL from the admin panel.
const SettingPaymentMinutes = "payment_minutes"

// ActiveStatuses are the non-final statuses.
var ActiveStatuses = []Status{
	contracts.StatusAwaitingRequisites,
	contracts.StatusAwaitingPayment,
	contracts.StatusPaymentReview,
}

const (
	codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // 32 symbols, no 0/O/1/I
	codeLength   = 6

	MaxItems        = 50
	MaxQuantity     = 99
	MaxCommentLen   = 500
	MaxRequisites   = 2000
	MaxReasonLen    = 300
	MaxCodeAttempts = 5
)

// NewCode returns a random human friendly order code such as "K7F2QX".
func NewCode() string {
	buf := make([]byte, codeLength)
	if _, err := rand.Read(buf); err != nil {
		panic(fmt.Sprintf("crypto/rand: %v", err))
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)&31]
	}
	return string(buf)
}

// NewEventID returns a random UUIDv4 string.
func NewEventID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("crypto/rand: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
