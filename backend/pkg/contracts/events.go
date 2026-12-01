package contracts

import (
	"strings"
	"time"
)

// OrdersStream is the JetStream stream that stores every order event.
const OrdersStream = "ORDERS"

// OrdersSubjects matches every order event subject.
const OrdersSubjects = "orders.>"

type OrderEventType string

const (
	EventOrderCreated     OrderEventType = "order.created"
	EventRequisitesSent   OrderEventType = "order.requisites_sent"
	EventReceiptSubmitted OrderEventType = "order.receipt_submitted"
	EventPaymentApproved  OrderEventType = "order.payment_approved"
	EventPaymentRejected  OrderEventType = "order.payment_rejected"
	EventOrderCancelled   OrderEventType = "order.cancelled"
	EventOrderExpired     OrderEventType = "order.expired"
	EventOrderCompleted   OrderEventType = "order.completed"
)

// Subject maps "order.created" to the NATS subject "orders.created".
func (t OrderEventType) Subject() string {
	return "orders." + strings.TrimPrefix(string(t), "order.")
}

// OrderEvent is published on every state change and carries a full snapshot
// of the order, so consumers never need to call back the order service.
type OrderEvent struct {
	ID         string         `json:"id"`
	Type       OrderEventType `json:"type"`
	OccurredAt time.Time      `json:"occurred_at"`
	Actor      Actor          `json:"actor"`
	ActorID    int64          `json:"actor_id,omitempty"`
	Reason     string         `json:"reason,omitempty"`
	Order      Order          `json:"order"`
}
