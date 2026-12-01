// Package orderclient calls the order service on behalf of the bot.
package orderclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Client struct {
	http *httpx.Client
}

func New(baseURL, token string) *Client {
	return &Client{http: httpx.NewClient(baseURL, token)}
}

func (c *Client) Get(ctx context.Context, id int64) (contracts.Order, error) {
	var o contracts.Order
	err := c.http.Do(ctx, http.MethodGet, fmt.Sprintf("/v1/orders/%d", id), nil, &o)
	return o, err
}

func (c *Client) GetByCode(ctx context.Context, code string) (contracts.Order, error) {
	var o contracts.Order
	err := c.http.Do(ctx, http.MethodGet, "/v1/orders/code/"+url.PathEscape(code), nil, &o)
	return o, err
}

// ListByCustomer returns the newest orders of a customer with the given statuses.
func (c *Client) ListByCustomer(ctx context.Context, customerID int64, statuses ...contracts.OrderStatus) ([]contracts.Order, error) {
	q := url.Values{}
	q.Set("customer_id", strconv.FormatInt(customerID, 10))
	if len(statuses) > 0 {
		ss := make([]string, len(statuses))
		for i, s := range statuses {
			ss[i] = string(s)
		}
		q.Set("status", strings.Join(ss, ","))
	}
	var out contracts.OrderList
	err := c.http.Do(ctx, http.MethodGet, "/v1/orders?"+q.Encode(), nil, &out)
	return out.Orders, err
}

func (c *Client) SendRequisites(ctx context.Context, id int64, text string, adminID int64, minutes int) (contracts.Order, error) {
	return c.post(ctx, id, "requisites", contracts.SendRequisitesRequest{Text: text, AdminID: adminID, PaymentMinutes: minutes})
}

// PaymentMinutes returns the default payment time from the order settings.
func (c *Client) PaymentMinutes(ctx context.Context) int {
	var s contracts.OrderSettings
	if err := c.http.Do(ctx, http.MethodGet, "/v1/settings", nil, &s); err != nil || s.PaymentMinutes <= 0 {
		return 15
	}
	return s.PaymentMinutes
}

func (c *Client) SubmitReceipt(ctx context.Context, id int64, req contracts.SubmitReceiptRequest) (contracts.Order, error) {
	return c.post(ctx, id, "receipt", req)
}

func (c *Client) Approve(ctx context.Context, id, adminID int64) (contracts.Order, error) {
	return c.post(ctx, id, "approve", contracts.AdminActionRequest{AdminID: adminID})
}

func (c *Client) Reject(ctx context.Context, id, adminID int64, reason string) (contracts.Order, error) {
	return c.post(ctx, id, "reject", contracts.AdminActionRequest{AdminID: adminID, Reason: reason})
}

func (c *Client) Complete(ctx context.Context, id, adminID int64) (contracts.Order, error) {
	return c.post(ctx, id, "complete", contracts.AdminActionRequest{AdminID: adminID})
}

func (c *Client) CancelByAdmin(ctx context.Context, id, adminID int64, reason string) (contracts.Order, error) {
	return c.post(ctx, id, "cancel", contracts.CancelOrderRequest{Actor: contracts.ActorAdmin, ActorID: adminID, Reason: reason})
}

func (c *Client) post(ctx context.Context, id int64, action string, body any) (contracts.Order, error) {
	var o contracts.Order
	err := c.http.Do(ctx, http.MethodPost, fmt.Sprintf("/v1/orders/%d/%s", id, action), body, &o)
	return o, err
}
