// Package httpapi exposes the order service over HTTP/JSON. It is an internal
// API: only the gateway and the bot call it.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"shopbot/order/internal/domain"
	"shopbot/order/internal/service"
	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Handler struct {
	log *slog.Logger
	svc *service.Orders
}

func New(log *slog.Logger, svc *service.Orders) *Handler {
	return &Handler{log: log, svc: svc}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	httpx.Health(mux)
	mux.HandleFunc("POST /v1/orders", h.create)
	mux.HandleFunc("GET /v1/orders", h.list)
	mux.HandleFunc("GET /v1/orders/{id}", h.get)
	mux.HandleFunc("GET /v1/orders/code/{code}", h.getByCode)
	mux.HandleFunc("POST /v1/orders/{id}/requisites", action(h, h.svc.SendRequisites))
	mux.HandleFunc("POST /v1/orders/{id}/receipt", action(h, h.svc.SubmitReceipt))
	mux.HandleFunc("POST /v1/orders/{id}/approve", action(h, h.svc.Approve))
	mux.HandleFunc("POST /v1/orders/{id}/reject", action(h, h.svc.Reject))
	mux.HandleFunc("POST /v1/orders/{id}/complete", action(h, h.svc.Complete))
	mux.HandleFunc("POST /v1/orders/{id}/cancel", action(h, h.svc.Cancel))

	mux.HandleFunc("GET /v1/admin/orders", h.adminList)

	// customer delivery data
	mux.HandleFunc("GET /v1/profiles/{customer_id}", h.getProfile)
	mux.HandleFunc("PUT /v1/profiles/{customer_id}", h.putProfile)

	// promo codes
	mux.HandleFunc("POST /v1/promos/check", h.checkPromo)
	mux.HandleFunc("GET /v1/promos/offers", h.promoOffers)
	mux.HandleFunc("GET /v1/promos", h.listPromos)
	mux.HandleFunc("POST /v1/promos", h.createPromo)
	mux.HandleFunc("POST /v1/promos/batch", h.generatePromos)
	mux.HandleFunc("GET /v1/promos/{id}", h.getPromo)
	mux.HandleFunc("PUT /v1/promos/{id}", h.updatePromo)
	mux.HandleFunc("DELETE /v1/promos/{id}", h.deletePromo)
	mux.HandleFunc("GET /v1/promos/batches/{batch}", h.batchPromos)
	mux.HandleFunc("DELETE /v1/promos/batches/{batch}", h.deleteBatch)
	mux.HandleFunc("GET /v1/stats", h.stats)
	mux.HandleFunc("GET /v1/settings", h.getSettings)
	mux.HandleFunc("PUT /v1/settings", h.putSettings)
	return mux
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req contracts.CreateOrderRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	o, err := h.svc.Create(r.Context(), req)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, o)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	customerID, _ := strconv.ParseInt(q.Get("customer_id"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	orders, err := h.svc.ListByCustomer(r.Context(), customerID, service.ParseStatuses(q.Get("status")), limit)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, contracts.OrderList{Orders: orders})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Get(r.Context(), id)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}

func (h *Handler) getByCode(w http.ResponseWriter, r *http.Request) {
	o, err := h.svc.GetByCode(r.Context(), r.PathValue("code"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}

// action adapts a "change status" use case to an HTTP handler.
func action[Req any](h *Handler, fn func(context.Context, int64, Req) (domain.Order, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		var req Req
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		o, err := fn(r.Context(), id, req)
		if err != nil {
			h.fail(w, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, o)
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid order id")
		return 0, false
	}
	return id, true
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	var unavailable *service.ProductUnavailableError
	switch {
	case errors.As(err, &unavailable):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "product_unavailable", unavailable.Error())
	case errors.Is(err, domain.ErrProfileRequired):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "profile_required", err.Error())
	case errors.Is(err, domain.ErrPromo):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "promo_invalid", err.Error())
	case errors.Is(err, domain.ErrConflict) && strings.Contains(err.Error(), ": "):
		httpx.WriteError(w, http.StatusConflict, "conflict", strings.TrimPrefix(err.Error(), domain.ErrConflict.Error()+": "))
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "order not found")
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", strings.TrimPrefix(err.Error(), domain.ErrInvalidInput.Error()+": "))
	case errors.Is(err, domain.ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "forbidden", "action is not allowed")
	case errors.Is(err, domain.ErrPaymentExpired):
		httpx.WriteError(w, http.StatusConflict, "payment_expired", "payment time is over")
	case errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "invalid_transition", err.Error())
	case errors.Is(err, domain.ErrTooManyActive):
		httpx.WriteError(w, http.StatusTooManyRequests, "too_many_orders", "too many active orders")
	default:
		h.log.Error("order request failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

// ---- profiles ----

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("customer_id"), 10, 64)
	p, err := h.svc.Profile(r.Context(), id)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) putProfile(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("customer_id"), 10, 64)
	var in contracts.Delivery
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	p, err := h.svc.SaveProfile(r.Context(), id, in)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

// ---- admin ----

func (h *Handler) adminList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	page, err := h.svc.ListAll(r.Context(), domain.AdminFilter{
		Statuses: service.ParseStatuses(q.Get("status")),
		Query:    q.Get("q"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	st, err := h.svc.Stats(r.Context(), days)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, st)
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, h.svc.Settings(r.Context()))
}

func (h *Handler) putSettings(w http.ResponseWriter, r *http.Request) {
	var in contracts.OrderSettings
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	out, err := h.svc.UpdateSettings(r.Context(), in)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}
