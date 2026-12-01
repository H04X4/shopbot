// Package httpapi is the public API (BFF) used by the Telegram Mini App.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	"shopbot/gateway/internal/auth"
	"shopbot/gateway/internal/clients"
	"shopbot/gateway/internal/ratelimit"
	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Deps struct {
	Catalog       *clients.Catalog
	Orders        *clients.Orders
	Bot           *clients.Bot
	Auth          httpx.Middleware
	Owners        []int64 // ADMIN_IDS
	ShopName      string
	CatalogURL    string
	OrderURL      string
	BotURL        string
	ImporterURL   string
	InternalToken string
	StaticDir     string
	RecordVisits  bool // off with DEV_AUTH so test users don't skew the statistics
}

type Handler struct {
	log      *slog.Logger
	catalog  *clients.Catalog
	orders   *clients.Orders
	bot      *clients.Bot
	authMW   httpx.Middleware
	checkout *ratelimit.Limiter
	shares   *ratelimit.Limiter
	staff    *staff
	deps     Deps
}

func New(log *slog.Logger, d Deps) *Handler {
	return &Handler{
		log:      log,
		catalog:  d.Catalog,
		orders:   d.Orders,
		bot:      d.Bot,
		authMW:   d.Auth,
		checkout: ratelimit.New(5, time.Minute),
		shares:   ratelimit.New(30, time.Minute),
		staff:    newStaff(log, d.Bot, d.Owners),
		deps:     d,
	}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	httpx.Health(mux)

	mux.HandleFunc("GET /api/catalog/categories", h.categories)
	mux.HandleFunc("GET /api/catalog/products", h.products)
	mux.HandleFunc("GET /api/catalog/products/{id}", h.product)

	mux.Handle("GET /api/me", h.authMW(http.HandlerFunc(h.me)))
	mux.Handle("GET /api/profile", h.authMW(http.HandlerFunc(h.profile)))
	mux.Handle("PUT /api/profile", h.authMW(http.HandlerFunc(h.saveProfile)))
	mux.Handle("POST /api/orders", h.authMW(http.HandlerFunc(h.createOrder)))
	mux.Handle("GET /api/orders", h.authMW(http.HandlerFunc(h.listOrders)))
	mux.Handle("GET /api/orders/{id}", h.authMW(http.HandlerFunc(h.getOrder)))
	mux.Handle("POST /api/orders/{id}/cancel", h.authMW(http.HandlerFunc(h.cancelOrder)))
	mux.Handle("POST /api/share/products/{id}", h.authMW(http.HandlerFunc(h.shareProduct)))
	mux.Handle("POST /api/promo/check", h.authMW(http.HandlerFunc(h.checkPromo)))
	mux.Handle("GET /api/promo/offers", h.authMW(http.HandlerFunc(h.promoOffers)))

	mux.HandleFunc("GET /api/config", h.config)
	h.adminRoutes(mux)
	if h.deps.StaticDir != "" {
		mux.Handle("/", spa(h.deps.StaticDir))
	}
	return mux
}

// ---- catalog ----

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) {
	out, err := h.catalog.Categories(r.Context())
	if err != nil {
		h.upstream(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=30")
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) products(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := h.catalog.Products(r.Context(), q.Get("category"), q.Get("q"))
	if err != nil {
		h.upstream(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=15")
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) product(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	out, err := h.catalog.Product(r.Context(), id)
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ---- customer ----

type meResponse struct {
	auth.User
	IsAdmin bool `json:"is_admin"`
}

// me is called once per Mini App launch: it also records the visit for the
// audience statistics (in the background, never slowing the response).
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if h.deps.RecordVisits {
		go h.recordVisit(u)
	}
	httpx.WriteJSON(w, http.StatusOK, meResponse{User: u, IsAdmin: h.staff.isAdmin(r.Context(), u.ID)})
}

func (h *Handler) recordVisit(u auth.User) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := h.bot.TouchUser(ctx, clients.SeenUser{
		UserID: u.ID, Username: u.Username, FirstName: u.FirstName, LastName: u.LastName,
		LanguageCode: u.LanguageCode, IsPremium: u.IsPremium, Source: "app",
	})
	if err != nil {
		h.log.Warn("record user visit", "user_id", u.ID, "err", err)
	}
}

type createOrderBody struct {
	Items     []contracts.CreateOrderItem `json:"items"`
	Comment   string                      `json:"comment"`
	PromoCode string                      `json:"promo_code"`
}

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if !h.checkout.Allow(u.ID) {
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "слишком много заказов, попробуйте через минуту")
		return
	}

	var body createOrderBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	o, err := h.orders.Create(r.Context(), contracts.CreateOrderRequest{
		Customer: contracts.Customer{
			ID:           u.ID,
			Username:     u.Username,
			FirstName:    u.FirstName,
			LastName:     u.LastName,
			LanguageCode: u.LanguageCode,
		},
		Items:     body.Items,
		Comment:   body.Comment,
		PromoCode: body.PromoCode,
	})
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, o)
}

// profile returns the customer's delivery data (needed before the first order).
func (h *Handler) profile(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	p, err := h.orders.Profile(r.Context(), u.ID)
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) saveProfile(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if !h.shares.Allow(u.ID) {
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "слишком часто, попробуйте через минуту")
		return
	}
	var body contracts.Delivery
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	p, err := h.orders.SaveProfile(r.Context(), u.ID, body)
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	out, err := h.orders.ListByCustomer(r.Context(), u.ID)
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.orders.Get(r.Context(), id)
	if err != nil {
		h.upstream(w, err)
		return
	}
	if o.Customer.ID != u.ID {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "order not found")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}

func (h *Handler) cancelOrder(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.orders.Cancel(r.Context(), id, contracts.CancelOrderRequest{
		Actor:   contracts.ActorClient,
		ActorID: u.ID,
		Reason:  "отменён покупателем",
	})
	if err != nil {
		var apiErr *httpx.APIError
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusForbidden {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "order not found")
			return
		}
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}

type promoCheckBody struct {
	Code  string                      `json:"code"`
	Items []contracts.CreateOrderItem `json:"items"`
}

// checkPromo shows the cart price with a promo code (the order is not created).
func (h *Handler) checkPromo(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if !h.shares.Allow(u.ID) {
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "слишком много попыток, подождите минуту")
		return
	}
	var body promoCheckBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	res, err := h.orders.CheckPromo(r.Context(), contracts.PromoCheckRequest{Code: body.Code, CustomerID: u.ID, Items: body.Items})
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

// promoOffers lists promo codes advertised in the shop for this customer.
func (h *Handler) promoOffers(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	raw, err := h.orders.PromoOffers(r.Context(), u.ID)
	if err != nil {
		h.upstream(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(raw)
}

// shareProduct prepares a product card for Telegram's "share to chat" dialog.
func (h *Handler) shareProduct(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	if !h.shares.Allow(u.ID) {
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "слишком часто, попробуйте через минуту")
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.catalog.Product(r.Context(), id)
	if err != nil {
		h.upstream(w, err)
		return
	}
	image := p.ImageURL
	if len(p.Images) > 0 {
		image = p.Images[0]
	}
	res, err := h.bot.ShareProduct(r.Context(), u.ID, clients.SharedProduct{
		ID: p.ID, Name: p.Name, Subtitle: p.Subtitle, Price: p.Price, OldPrice: p.OldPrice, Image: image,
	})
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

// ---- helpers ----

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return 0, false
	}
	return id, true
}

// upstream forwards 4xx errors of internal services and hides 5xx ones.
func (h *Handler) upstream(w http.ResponseWriter, err error) {
	var apiErr *httpx.APIError
	if errors.As(err, &apiErr) && apiErr.Status < 500 {
		httpx.WriteError(w, apiErr.Status, apiErr.Code, apiErr.Message)
		return
	}
	h.log.Error("upstream request failed", "err", err)
	httpx.WriteError(w, http.StatusBadGateway, "upstream", "сервис временно недоступен")
}

// CORS allows the listed origins (only needed when the Mini App is hosted
// on a different domain than the API).
func CORS(origins []string) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		if len(origins) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (slices.Contains(origins, "*") || slices.Contains(origins, origin)) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
				w.Header().Set("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
