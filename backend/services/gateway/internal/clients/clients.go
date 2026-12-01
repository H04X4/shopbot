// Package clients holds typed clients for the internal services.
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Catalog struct{ http *httpx.Client }

func NewCatalog(baseURL, token string) *Catalog {
	return &Catalog{http: httpx.NewClient(baseURL, token)}
}

func (c *Catalog) Categories(ctx context.Context) (contracts.CategoryList, error) {
	var out contracts.CategoryList
	err := c.http.Do(ctx, http.MethodGet, "/v1/categories", nil, &out)
	return out, err
}

func (c *Catalog) Products(ctx context.Context, category, query string) (contracts.ProductList, error) {
	q := url.Values{}
	if category != "" {
		q.Set("category", category)
	}
	if query != "" {
		q.Set("q", query)
	}
	path := "/v1/products"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out contracts.ProductList
	err := c.http.Do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (c *Catalog) Product(ctx context.Context, id int64) (contracts.Product, error) {
	var out contracts.Product
	err := c.http.Do(ctx, http.MethodGet, fmt.Sprintf("/v1/products/%d", id), nil, &out)
	return out, err
}

type Orders struct{ http *httpx.Client }

func NewOrders(baseURL, token string) *Orders {
	return &Orders{http: httpx.NewClient(baseURL, token)}
}

func (c *Orders) Create(ctx context.Context, req contracts.CreateOrderRequest) (contracts.Order, error) {
	var out contracts.Order
	err := c.http.Do(ctx, http.MethodPost, "/v1/orders", req, &out)
	return out, err
}

func (c *Orders) ListByCustomer(ctx context.Context, customerID int64) (contracts.OrderList, error) {
	var out contracts.OrderList
	err := c.http.Do(ctx, http.MethodGet, "/v1/orders?customer_id="+strconv.FormatInt(customerID, 10), nil, &out)
	return out, err
}

func (c *Orders) Get(ctx context.Context, id int64) (contracts.Order, error) {
	var out contracts.Order
	err := c.http.Do(ctx, http.MethodGet, fmt.Sprintf("/v1/orders/%d", id), nil, &out)
	return out, err
}

func (c *Orders) Profile(ctx context.Context, customerID int64) (contracts.Profile, error) {
	var out contracts.Profile
	err := c.http.Do(ctx, http.MethodGet, "/v1/profiles/"+strconv.FormatInt(customerID, 10), nil, &out)
	return out, err
}

func (c *Orders) SaveProfile(ctx context.Context, customerID int64, d contracts.Delivery) (contracts.Profile, error) {
	var out contracts.Profile
	err := c.http.Do(ctx, http.MethodPut, "/v1/profiles/"+strconv.FormatInt(customerID, 10), d, &out)
	return out, err
}

func (c *Orders) Cancel(ctx context.Context, id int64, req contracts.CancelOrderRequest) (contracts.Order, error) {
	var out contracts.Order
	err := c.http.Do(ctx, http.MethodPost, fmt.Sprintf("/v1/orders/%d/cancel", id), req, &out)
	return out, err
}

// ---- admin actions on orders ----

func (c *Orders) post(ctx context.Context, id int64, action string, body any) (contracts.Order, error) {
	var out contracts.Order
	err := c.http.Do(ctx, http.MethodPost, fmt.Sprintf("/v1/orders/%d/%s", id, action), body, &out)
	return out, err
}

func (c *Orders) SendRequisites(ctx context.Context, id int64, text string, adminID int64, minutes int) (contracts.Order, error) {
	return c.post(ctx, id, "requisites", contracts.SendRequisitesRequest{Text: text, AdminID: adminID, PaymentMinutes: minutes})
}

func (c *Orders) Approve(ctx context.Context, id, adminID int64) (contracts.Order, error) {
	return c.post(ctx, id, "approve", contracts.AdminActionRequest{AdminID: adminID})
}

func (c *Orders) Reject(ctx context.Context, id, adminID int64, reason string) (contracts.Order, error) {
	return c.post(ctx, id, "reject", contracts.AdminActionRequest{AdminID: adminID, Reason: reason})
}

func (c *Orders) Complete(ctx context.Context, id, adminID int64) (contracts.Order, error) {
	return c.post(ctx, id, "complete", contracts.AdminActionRequest{AdminID: adminID})
}

func (c *Orders) Settings(ctx context.Context) (contracts.OrderSettings, error) {
	var out contracts.OrderSettings
	err := c.http.Do(ctx, http.MethodGet, "/v1/settings", nil, &out)
	return out, err
}

func (c *Orders) UpdateSettings(ctx context.Context, s contracts.OrderSettings) (contracts.OrderSettings, error) {
	var out contracts.OrderSettings
	err := c.http.Do(ctx, http.MethodPut, "/v1/settings", s, &out)
	return out, err
}

// ---- bot internal API ----

type Bot struct{ http *httpx.Client }

func NewBot(baseURL, token string) *Bot {
	return &Bot{http: httpx.NewClient(baseURL, token)}
}

type BotInfo struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

func (c *Bot) Info(ctx context.Context) (BotInfo, error) {
	var out BotInfo
	err := c.http.Do(ctx, http.MethodGet, "/v1/info", nil, &out)
	return out, err
}

type Admin struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	AddedBy   int64  `json:"added_by,omitempty"`
}

type AdminList struct {
	Owners []int64 `json:"owners"`
	Admins []Admin `json:"admins"`
}

func (c *Bot) Admins(ctx context.Context) (AdminList, error) {
	var out AdminList
	err := c.http.Do(ctx, http.MethodGet, "/v1/admins", nil, &out)
	return out, err
}

func (c *Bot) AddAdmin(ctx context.Context, a Admin) (AdminList, error) {
	var out AdminList
	err := c.http.Do(ctx, http.MethodPost, "/v1/admins", a, &out)
	return out, err
}

func (c *Bot) RemoveAdmin(ctx context.Context, id int64) (AdminList, error) {
	var out AdminList
	err := c.http.Do(ctx, http.MethodDelete, "/v1/admins/"+strconv.FormatInt(id, 10), nil, &out)
	return out, err
}

type BotSettings struct {
	DefaultRequisites string `json:"default_requisites"`
}

func (c *Bot) Settings(ctx context.Context) (BotSettings, error) {
	var out BotSettings
	err := c.http.Do(ctx, http.MethodGet, "/v1/settings", nil, &out)
	return out, err
}

func (c *Bot) UpdateSettings(ctx context.Context, s BotSettings) (BotSettings, error) {
	var out BotSettings
	err := c.http.Do(ctx, http.MethodPut, "/v1/settings", s, &out)
	return out, err
}

// SeenUser is reported to the bot service when someone opens the Mini App.
type SeenUser struct {
	UserID       int64  `json:"user_id"`
	Username     string `json:"username,omitempty"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
	IsPremium    bool   `json:"is_premium,omitempty"`
	Source       string `json:"source,omitempty"`
}

func (c *Bot) TouchUser(ctx context.Context, u SeenUser) error {
	return c.http.Do(ctx, http.MethodPost, "/v1/users/seen", u, nil)
}

// SharedProduct describes a product for the share card.
type SharedProduct struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Subtitle string `json:"subtitle,omitempty"`
	Price    int64  `json:"price"`
	OldPrice int64  `json:"old_price,omitempty"`
	Image    string `json:"image,omitempty"`
}

type ShareResult struct {
	PreparedID string `json:"prepared_id"`
	Link       string `json:"link"`
}

// ShareProduct asks the bot to prepare a product card for Telegram's share dialog.
func (c *Bot) ShareProduct(ctx context.Context, userID int64, p SharedProduct) (ShareResult, error) {
	var out ShareResult
	err := c.http.Do(ctx, http.MethodPost, "/v1/share/product", map[string]any{"user_id": userID, "product": p}, &out)
	return out, err
}

// ---- promo codes ----

func (c *Orders) CheckPromo(ctx context.Context, req contracts.PromoCheckRequest) (contracts.PromoCheck, error) {
	var out contracts.PromoCheck
	err := c.http.Do(ctx, http.MethodPost, "/v1/promos/check", req, &out)
	return out, err
}

func (c *Orders) PromoOffers(ctx context.Context, customerID int64) (json.RawMessage, error) {
	var out json.RawMessage
	err := c.http.Do(ctx, http.MethodGet, "/v1/promos/offers?customer_id="+strconv.FormatInt(customerID, 10), nil, &out)
	return out, err
}
