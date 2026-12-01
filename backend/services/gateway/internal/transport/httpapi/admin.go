package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"shopbot/gateway/internal/auth"
	"shopbot/gateway/internal/clients"
	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

// staff answers "is this user a shop admin?": owners from ADMIN_IDS plus
// admins stored by the bot service (cached for a few seconds).
type staff struct {
	log    *slog.Logger
	bot    *clients.Bot
	owners []int64

	mu      sync.Mutex
	admins  map[int64]bool
	fetched time.Time
}

func newStaff(log *slog.Logger, bot *clients.Bot, owners []int64) *staff {
	return &staff{log: log, bot: bot, owners: owners}
}

func (s *staff) isAdmin(ctx context.Context, userID int64) bool {
	if slices.Contains(s.owners, userID) {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.fetched) > 10*time.Second || (!s.admins[userID] && time.Since(s.fetched) > 2*time.Second) {
		list, err := s.bot.Admins(ctx)
		if err != nil {
			s.log.Warn("load admins from bot service", "err", err)
		} else {
			s.admins = map[int64]bool{}
			for _, a := range list.Admins {
				s.admins[a.UserID] = true
			}
			s.fetched = time.Now()
		}
	}
	return s.admins[userID]
}

func (s *staff) invalidate() {
	s.mu.Lock()
	s.fetched = time.Time{}
	s.mu.Unlock()
}

// adminOnly lets through authenticated shop admins only.
func (h *Handler) adminOnly(next http.HandlerFunc) http.Handler {
	return h.authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, _ := auth.UserFrom(r.Context())
		if !h.staff.isAdmin(r.Context(), u.ID) {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "нет доступа к управлению магазином")
			return
		}
		next(w, r)
	}))
}

func (h *Handler) adminRoutes(mux *http.ServeMux) {
	catalog := h.proxy(h.deps.CatalogURL, "/api/admin", "/v1", true)
	orders := h.proxy(h.deps.OrderURL, "/api/admin", "/v1", false)
	adminOrders := h.proxy(h.deps.OrderURL, "/api/admin/orders", "/v1/admin/orders", false)
	bot := h.proxy(h.deps.BotURL, "/api/admin/chat", "/v1/admin-chat", false)
	users := h.proxy(h.deps.BotURL, "/api/admin/users", "/v1/users", false)
	upload := h.proxy(h.deps.CatalogURL, "/api/admin/media", "/v1/media", false)
	importer := h.proxy(h.deps.ImporterURL, "/api/admin/import", "/v1", false)
	promos := h.proxy(h.deps.OrderURL, "/api/admin/promos", "/v1/promos", false)

	// statistics and orders
	mux.Handle("GET /api/admin/stats", h.adminOnly(orders))
	mux.Handle("GET /api/admin/users/stats", h.adminOnly(users))
	mux.Handle("GET /api/admin/orders", h.adminOnly(adminOrders))
	mux.Handle("GET /api/admin/orders/{id}", h.adminOnly(orders))
	mux.Handle("POST /api/admin/orders/{id}/{action}", h.adminOnly(h.orderAction))

	// catalog
	mux.Handle("GET /api/admin/categories", h.adminOnly(catalog))
	mux.Handle("POST /api/admin/categories", h.adminOnly(catalog))
	mux.Handle("PUT /api/admin/categories/{id}", h.adminOnly(catalog))
	mux.Handle("DELETE /api/admin/categories/{id}", h.adminOnly(catalog))
	mux.Handle("GET /api/admin/products", h.adminOnly(catalog))
	mux.Handle("POST /api/admin/products", h.adminOnly(catalog))
	mux.Handle("GET /api/admin/products/{id}", h.adminOnly(catalog))
	mux.Handle("PUT /api/admin/products/{id}", h.adminOnly(catalog))
	mux.Handle("DELETE /api/admin/products/{id}", h.adminOnly(catalog))
	mux.Handle("POST /api/admin/media", h.adminOnly(upload))

	// product import from other stores
	mux.Handle("GET /api/admin/import/{path...}", h.adminOnly(importer))
	mux.Handle("POST /api/admin/import/{path...}", h.adminOnly(importer))

	// promo codes
	mux.Handle("GET /api/admin/promos", h.adminOnly(promos))
	mux.Handle("POST /api/admin/promos", h.adminOnly(promos))
	mux.Handle("POST /api/admin/promos/batch", h.adminOnly(promos))
	mux.Handle("GET /api/admin/promos/{id}", h.adminOnly(promos))
	mux.Handle("PUT /api/admin/promos/{id}", h.adminOnly(promos))
	mux.Handle("DELETE /api/admin/promos/{id}", h.adminOnly(promos))
	mux.Handle("GET /api/admin/promos/batches/{batch}", h.adminOnly(promos))
	mux.Handle("DELETE /api/admin/promos/batches/{batch}", h.adminOnly(promos))

	// uploaded photos are public
	mux.Handle("GET /media/{name}", h.proxy(h.deps.CatalogURL, "/media", "/media", false))

	// admin chat, admins, settings
	mux.Handle("GET /api/admin/chat", h.adminOnly(bot))
	mux.Handle("PUT /api/admin/chat", h.adminOnly(bot))
	mux.Handle("DELETE /api/admin/chat", h.adminOnly(bot))
	mux.Handle("GET /api/admin/admins", h.adminOnly(h.listAdmins))
	mux.Handle("POST /api/admin/admins", h.adminOnly(h.addAdmin))
	mux.Handle("DELETE /api/admin/admins/{id}", h.adminOnly(h.removeAdmin))
	mux.Handle("GET /api/admin/settings", h.adminOnly(h.getSettings))
	mux.Handle("PUT /api/admin/settings", h.adminOnly(h.putSettings))
}

// proxy forwards a request to an internal service, replacing the path prefix
// and adding the service token. withAll adds ?all=1 to GET requests so the
// catalog also returns hidden products.
func (h *Handler) proxy(target, from, to string, withAll bool) http.HandlerFunc {
	base, err := url.Parse(target)
	if err != nil {
		panic(err)
	}
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(base)
			pr.Out.URL.Path = strings.TrimRight(base.Path, "/") + to + strings.TrimPrefix(pr.In.URL.Path, from)
			pr.Out.URL.RawPath = ""
			if withAll && pr.In.Method == http.MethodGet {
				q := pr.Out.URL.Query()
				q.Set("all", "1")
				pr.Out.URL.RawQuery = q.Encode()
			}
			if u, ok := auth.UserFrom(pr.In.Context()); ok { // who did it, for audit
				q := pr.Out.URL.Query()
				q.Set("admin_id", strconv.FormatInt(u.ID, 10))
				pr.Out.URL.RawQuery = q.Encode()
			}
			pr.Out.Header.Del("Authorization")
			pr.Out.Header.Set(httpx.InternalTokenHeader, h.deps.InternalToken)
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			h.log.Error("admin proxy", "target", target, "err", err)
			httpx.WriteError(w, http.StatusBadGateway, "upstream", "сервис временно недоступен")
		},
	}
	return rp.ServeHTTP
}

type actionBody struct {
	Text           string `json:"text"`
	Reason         string `json:"reason"`
	PaymentMinutes int    `json:"payment_minutes"`
}

// orderAction performs an admin action on behalf of the current user.
func (h *Handler) orderAction(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body actionBody
	_ = httpx.DecodeJSON(r, &body) // empty body is fine for most actions

	var (
		o   contracts.Order
		err error
	)
	switch r.PathValue("action") {
	case "requisites":
		o, err = h.orders.SendRequisites(r.Context(), id, body.Text, u.ID, body.PaymentMinutes)
	case "approve":
		o, err = h.orders.Approve(r.Context(), id, u.ID)
	case "reject":
		o, err = h.orders.Reject(r.Context(), id, u.ID, body.Reason)
	case "complete":
		o, err = h.orders.Complete(r.Context(), id, u.ID)
	case "cancel":
		o, err = h.orders.Cancel(r.Context(), id, contracts.CancelOrderRequest{
			Actor: contracts.ActorAdmin, ActorID: u.ID, Reason: body.Reason,
		})
	default:
		httpx.WriteError(w, http.StatusNotFound, "not_found", "unknown action")
		return
	}
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}

// ---- admins ----

func (h *Handler) listAdmins(w http.ResponseWriter, r *http.Request) {
	list, err := h.bot.Admins(r.Context())
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) addAdmin(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var a clients.Admin
	if err := httpx.DecodeJSON(r, &a); err != nil || a.UserID <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "укажите Telegram ID")
		return
	}
	a.AddedBy = u.ID
	list, err := h.bot.AddAdmin(r.Context(), a)
	if err != nil {
		h.upstream(w, err)
		return
	}
	h.staff.invalidate()
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) removeAdmin(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if id == u.ID {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "нельзя удалить самого себя")
		return
	}
	list, err := h.bot.RemoveAdmin(r.Context(), id)
	if err != nil {
		h.upstream(w, err)
		return
	}
	h.staff.invalidate()
	httpx.WriteJSON(w, http.StatusOK, list)
}

// ---- settings: combined from the order and bot services ----

type settingsResponse struct {
	PaymentMinutes    int    `json:"payment_minutes"`
	DefaultRequisites string `json:"default_requisites"`
	BotUsername       string `json:"bot_username"`
	ShopName          string `json:"shop_name"`
}

type settingsUpdate struct {
	PaymentMinutes    *int    `json:"payment_minutes"`
	DefaultRequisites *string `json:"default_requisites"`
}

func (h *Handler) loadSettings(ctx context.Context) (settingsResponse, error) {
	os, err := h.orders.Settings(ctx)
	if err != nil {
		return settingsResponse{}, err
	}
	bs, err := h.bot.Settings(ctx)
	if err != nil {
		return settingsResponse{}, err
	}
	resp := settingsResponse{PaymentMinutes: os.PaymentMinutes, DefaultRequisites: bs.DefaultRequisites, ShopName: h.deps.ShopName}
	if info, err := h.bot.Info(ctx); err == nil {
		resp.BotUsername = info.Username
	}
	return resp, nil
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.loadSettings(r.Context())
	if err != nil {
		h.upstream(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) putSettings(w http.ResponseWriter, r *http.Request) {
	var in settingsUpdate
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if in.PaymentMinutes != nil {
		if _, err := h.orders.UpdateSettings(r.Context(), contracts.OrderSettings{PaymentMinutes: *in.PaymentMinutes}); err != nil {
			h.upstream(w, err)
			return
		}
	}
	if in.DefaultRequisites != nil {
		if _, err := h.bot.UpdateSettings(r.Context(), clients.BotSettings{DefaultRequisites: *in.DefaultRequisites}); err != nil {
			h.upstream(w, err)
			return
		}
	}
	h.getSettings(w, r)
}

// ---- public config for the Mini App ----

type configResponse struct {
	ShopName       string `json:"shop_name"`
	PaymentMinutes int    `json:"payment_minutes"`
	BotUsername    string `json:"bot_username,omitempty"`
}

func (h *Handler) config(w http.ResponseWriter, r *http.Request) {
	resp := configResponse{ShopName: h.deps.ShopName, PaymentMinutes: 15}
	if s, err := h.orders.Settings(r.Context()); err == nil {
		resp.PaymentMinutes = s.PaymentMinutes
	}
	if info, err := h.bot.Info(r.Context()); err == nil {
		resp.BotUsername = info.Username
	}
	w.Header().Set("Cache-Control", "public, max-age=30")
	httpx.WriteJSON(w, http.StatusOK, resp)
}
