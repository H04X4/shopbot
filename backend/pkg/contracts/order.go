// Package contracts holds the DTOs shared between services: the public HTTP
// API of the order and catalog services and the event payloads on the bus.
package contracts

import (
	"strings"
	"time"
)

// OrderStatus is the lifecycle state of an order.
//
//	awaiting_requisites ─▶ awaiting_payment ─▶ payment_review ─▶ paid ─▶ completed
//	        │                 ▲     │                │
//	        │                 └─────┼── rejected ────┘
//	        ▼                       ▼
//	    cancelled               expired / cancelled
type OrderStatus string

const (
	StatusAwaitingRequisites OrderStatus = "awaiting_requisites"
	StatusAwaitingPayment    OrderStatus = "awaiting_payment"
	StatusPaymentReview      OrderStatus = "payment_review"
	StatusPaid               OrderStatus = "paid"
	StatusCompleted          OrderStatus = "completed"
	StatusCancelled          OrderStatus = "cancelled"
	StatusExpired            OrderStatus = "expired"
)

// Label is the human readable (Russian) status name used in bot messages.
func (s OrderStatus) Label() string {
	switch s {
	case StatusAwaitingRequisites:
		return "Ожидает реквизитов"
	case StatusAwaitingPayment:
		return "Ожидает оплаты"
	case StatusPaymentReview:
		return "Проверка платежа"
	case StatusPaid:
		return "Оплачен · принят в работу"
	case StatusCompleted:
		return "Выполнен"
	case StatusCancelled:
		return "Отменён"
	case StatusExpired:
		return "Время оплаты истекло"
	default:
		return string(s)
	}
}

// IsFinal reports whether no further transitions are possible.
func (s OrderStatus) IsFinal() bool {
	return s == StatusCompleted || s == StatusCancelled || s == StatusExpired
}

// Actor tells who initiated a change.
type Actor string

const (
	ActorClient Actor = "client"
	ActorAdmin  Actor = "admin"
	ActorSystem Actor = "system"
)

type Customer struct {
	ID           int64  `json:"id"`
	Username     string `json:"username,omitempty"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
}

type OrderItem struct {
	ProductID int64    `json:"product_id"`
	Name      string   `json:"name"`
	Icon      string   `json:"icon,omitempty"`
	ImageURL  string   `json:"image_url,omitempty"`
	Gradient  []string `json:"gradient,omitempty"`
	Price     int64    `json:"price"` // minor units (kopecks)
	Quantity  int      `json:"quantity"`
	Subtotal  int64    `json:"subtotal"`
}

type Receipt struct {
	FileID      string    `json:"file_id"`
	FileName    string    `json:"file_name,omitempty"`
	SubmittedAt time.Time `json:"submitted_at"`
}

type StatusChange struct {
	Status OrderStatus `json:"status"`
	Actor  Actor       `json:"actor"`
	Note   string      `json:"note,omitempty"`
	At     time.Time   `json:"at"`
}

type Order struct {
	ID              int64          `json:"id"`
	Code            string         `json:"code"`
	Customer        Customer       `json:"customer"`
	Items           []OrderItem    `json:"items"`
	Subtotal        int64          `json:"subtotal"`             // before discount
	Discount        int64          `json:"discount,omitempty"`   // promo code discount
	PromoCode       string         `json:"promo_code,omitempty"` // applied promo code
	Total           int64          `json:"total"`                // to pay: subtotal - discount
	Currency        string         `json:"currency"`
	Status          OrderStatus    `json:"status"`
	Comment         string         `json:"comment,omitempty"`
	Requisites      string         `json:"requisites,omitempty"`
	PaymentDeadline *time.Time     `json:"payment_deadline,omitempty"`
	Receipt         *Receipt       `json:"receipt,omitempty"`
	CancelReason    string         `json:"cancel_reason,omitempty"`
	Delivery        *Delivery      `json:"delivery,omitempty"` // copied from the profile at checkout
	History         []StatusChange `json:"history"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// ItemsCount returns the total number of units in the order.
func (o Order) ItemsCount() int {
	n := 0
	for _, it := range o.Items {
		n += it.Quantity
	}
	return n
}

// Delivery says who receives an order and where. Every order keeps its own
// copy, so later profile edits do not change past orders.
type Delivery struct {
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"` // +79991234567
	City      string `json:"city"`
	Address   string `json:"address"` // street and house
	Apartment string `json:"apartment,omitempty"`
	Postcode  string `json:"postcode,omitempty"`
	Comment   string `json:"comment,omitempty"` // for the courier
}

// AddressLine is the address in one line: "Москва, ул. Ленина, 1, кв. 5, 101000".
func (d Delivery) AddressLine() string {
	parts := []string{}
	for _, p := range []string{d.City, d.Address} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if a := strings.TrimSpace(d.Apartment); a != "" {
		if strings.Trim(a, "0123456789") == "" {
			a = "кв. " + a
		}
		parts = append(parts, a)
	}
	if pc := strings.TrimSpace(d.Postcode); pc != "" {
		parts = append(parts, pc)
	}
	return strings.Join(parts, ", ")
}

// PhoneLabel formats a Russian number as "+7 999 123-45-67".
func PhoneLabel(phone string) string {
	if len(phone) != 12 || !strings.HasPrefix(phone, "+7") {
		return phone
	}
	d := phone[2:]
	return "+7 " + d[:3] + " " + d[3:6] + "-" + d[6:8] + "-" + d[8:]
}

// Profile is the delivery data a customer saved in the Mini App. Orders can
// only be placed with a complete profile.
type Profile struct {
	Delivery
	Complete  bool       `json:"complete"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// ---- order service HTTP API ----

type CreateOrderItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

type CreateOrderRequest struct {
	Customer  Customer          `json:"customer"`
	Items     []CreateOrderItem `json:"items"`
	Comment   string            `json:"comment,omitempty"`
	PromoCode string            `json:"promo_code,omitempty"`
}

type SendRequisitesRequest struct {
	Text    string `json:"text"`
	AdminID int64  `json:"admin_id"`
	// PaymentMinutes overrides the default payment time for this order (e.g. 15 or 30).
	PaymentMinutes int `json:"payment_minutes,omitempty"`
}

type SubmitReceiptRequest struct {
	CustomerID int64  `json:"customer_id"`
	FileID     string `json:"file_id"`
	FileName   string `json:"file_name,omitempty"`
}

type AdminActionRequest struct {
	AdminID int64  `json:"admin_id"`
	Reason  string `json:"reason,omitempty"`
}

type CancelOrderRequest struct {
	Actor   Actor  `json:"actor"`
	ActorID int64  `json:"actor_id"`
	Reason  string `json:"reason,omitempty"`
}

type OrderList struct {
	Orders []Order `json:"orders"`
}

// ---- admin ----

// Period aggregates orders created within a time range. Revenue counts paid
// and completed orders only.
type Period struct {
	Orders    int   `json:"orders"`
	Paid      int   `json:"paid"`
	Revenue   int64 `json:"revenue"`
	AvgCheck  int64 `json:"avg_check"`
	Customers int   `json:"customers"` // distinct customers who placed an order
	Buyers    int   `json:"buyers"`    // distinct customers with a paid order
}

type DailyStat struct {
	Date    string `json:"date"` // YYYY-MM-DD in the shop time zone
	Orders  int    `json:"orders"`
	Revenue int64  `json:"revenue"`
}

type TopProduct struct {
	ProductID int64    `json:"product_id"`
	Name      string   `json:"name"`
	Icon      string   `json:"icon,omitempty"`
	Gradient  []string `json:"gradient,omitempty"`
	Quantity  int      `json:"quantity"`
	Revenue   int64    `json:"revenue"`
}

type Stats struct {
	Today       Period              `json:"today"`
	Week        Period              `json:"week"`
	Month       Period              `json:"month"`
	Total       Period              `json:"total"`
	Customers   int                 `json:"customers"`
	ByStatus    map[OrderStatus]int `json:"by_status"`
	Daily       []DailyStat         `json:"daily"`
	TopProducts []TopProduct        `json:"top_products"`
}

type OrderSettings struct {
	PaymentMinutes int `json:"payment_minutes"`
}

type OrderPage struct {
	Orders []Order `json:"orders"`
	Total  int     `json:"total"`
}
