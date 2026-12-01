package contracts

import "time"

type PromoKind string

const (
	PromoPercent PromoKind = "percent" // Value is percent (1..99)
	PromoFixed   PromoKind = "fixed"   // Value is kopecks
)

// Promo is a discount code. Codes generated in bulk share a Batch name.
type Promo struct {
	ID             int64      `json:"id"`
	Code           string     `json:"code"`
	Title          string     `json:"title,omitempty"`
	Kind           PromoKind  `json:"kind"`
	Value          int64      `json:"value"`
	MaxDiscount    int64      `json:"max_discount,omitempty"` // kopecks, 0 = no cap (percent only)
	MinOrder       int64      `json:"min_order,omitempty"`    // kopecks
	FirstOrderOnly bool       `json:"first_order_only"`
	MaxUses        int        `json:"max_uses"`     // 0 = unlimited
	PerCustomer    int        `json:"per_customer"` // 0 = unlimited
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	IsActive       bool       `json:"is_active"`
	ShowInShop     bool       `json:"show_in_shop"`
	Batch          string     `json:"batch,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`

	// Statistics (read only).
	Uses          int   `json:"uses"`           // orders placed with the code (cancelled ones don't count)
	PaidUses      int   `json:"paid_uses"`      // of them paid or completed
	DiscountTotal int64 `json:"discount_total"` // discount given on paid orders
}

type PromoBatch struct {
	Batch    string `json:"batch"`
	Count    int    `json:"count"`
	Used     int    `json:"used"`
	Template Promo  `json:"template"`
}

type PromoList struct {
	Promos  []Promo      `json:"promos"`
	Batches []PromoBatch `json:"batches"`
}

// PromoBatchRequest generates Count one-time codes from a template.
type PromoBatchRequest struct {
	Count    int    `json:"count"`
	Prefix   string `json:"prefix,omitempty"`
	Batch    string `json:"batch,omitempty"` // name, generated when empty
	Template Promo  `json:"template"`
}

type PromoCheckRequest struct {
	Code       string            `json:"code"`
	CustomerID int64             `json:"customer_id"`
	Items      []CreateOrderItem `json:"items"`
}

// PromoCheck is the price of a cart with the promo applied.
type PromoCheck struct {
	Code     string    `json:"code"`
	Title    string    `json:"title,omitempty"`
	Kind     PromoKind `json:"kind"`
	Value    int64     `json:"value"`
	Subtotal int64     `json:"subtotal"`
	Discount int64     `json:"discount"`
	Total    int64     `json:"total"`
}

// PromoOffer is a promo advertised in the shop to a particular customer.
type PromoOffer struct {
	Code           string     `json:"code"`
	Title          string     `json:"title,omitempty"`
	Kind           PromoKind  `json:"kind"`
	Value          int64      `json:"value"`
	MinOrder       int64      `json:"min_order,omitempty"`
	FirstOrderOnly bool       `json:"first_order_only"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}
