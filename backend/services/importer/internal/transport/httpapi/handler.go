// Package httpapi exposes product import to the gateway (admins only).
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"shopbot/importer/internal/service"
	"shopbot/importer/internal/source"
	"shopbot/pkg/httpx"
)

type Handler struct {
	log *slog.Logger
	svc *service.Importer
}

func New(log *slog.Logger, svc *service.Importer) *Handler {
	return &Handler{log: log, svc: svc}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	httpx.Health(mux)
	mux.HandleFunc("GET /v1/sources", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, h.svc.Sources())
	})
	mux.HandleFunc("GET /v1/{source}/search", h.search)
	mux.HandleFunc("GET /v1/{source}/products/{id}", h.preview)
	mux.HandleFunc("POST /v1/{source}/products/{id}/import", h.importProduct)
	return mux
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	res, err := h.svc.Search(r.Context(), r.PathValue("source"), q.Get("category"), q.Get("q"), page)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) preview(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Preview(r.Context(), r.PathValue("source"), r.PathValue("id"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) importProduct(w http.ResponseWriter, r *http.Request) {
	var req service.ImportRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	p, err := h.svc.Import(r.Context(), r.PathValue("source"), r.PathValue("id"), req)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, p)
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	var apiErr *httpx.APIError
	switch {
	case errors.Is(err, source.ErrLimited):
		httpx.WriteError(w, http.StatusServiceUnavailable, "source_limited", err.Error())
	case errors.Is(err, source.ErrDown):
		httpx.WriteError(w, http.StatusGatewayTimeout, "source_down", err.Error())
	case errors.Is(err, source.ErrNotFound), errors.Is(err, service.ErrUnknownSource):
		httpx.WriteError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, service.ErrAlreadyAdded):
		httpx.WriteError(w, http.StatusConflict, "already_added", err.Error())
	case errors.Is(err, service.ErrInvalidInput):
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", strings.TrimPrefix(err.Error(), service.ErrInvalidInput.Error()+": "))
	case errors.As(err, &apiErr) && apiErr.Status < 500:
		httpx.WriteError(w, apiErr.Status, apiErr.Code, apiErr.Message)
	default:
		h.log.Error("import failed", "err", err)
		httpx.WriteError(w, http.StatusBadGateway, "upstream", "не удалось получить данные, попробуйте ещё раз")
	}
}
