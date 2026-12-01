// Package httpapi exposes the catalog over HTTP/JSON.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"shopbot/catalog/internal/domain"
	"shopbot/catalog/internal/media"
	"shopbot/catalog/internal/service"
	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Handler struct {
	log   *slog.Logger
	svc   *service.Catalog
	media *media.Store
}

func New(log *slog.Logger, svc *service.Catalog, mediaStore *media.Store) *Handler {
	return &Handler{log: log, svc: svc, media: mediaStore}
}

// Routes: GET endpoints serve the shop; ?all=1 also returns hidden items
// (admin panel). Write endpoints are called by the gateway for admins only.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	httpx.Health(mux)
	mux.HandleFunc("GET /v1/categories", h.categories)
	mux.HandleFunc("POST /v1/categories", h.createCategory)
	mux.HandleFunc("PUT /v1/categories/{id}", h.updateCategory)
	mux.HandleFunc("DELETE /v1/categories/{id}", h.deleteCategory)

	mux.HandleFunc("GET /v1/products", h.products)
	mux.HandleFunc("GET /v1/products/{id}", h.product)
	mux.HandleFunc("POST /v1/products", h.createProduct)
	mux.HandleFunc("PUT /v1/products/{id}", h.updateProduct)
	mux.HandleFunc("DELETE /v1/products/{id}", h.deleteProduct)

	mux.HandleFunc("POST /v1/media", h.upload)
	mux.HandleFunc("GET /media/{name}", func(w http.ResponseWriter, r *http.Request) {
		h.media.Serve(w, r, r.PathValue("name"))
	})
	return mux
}

func all(r *http.Request) bool { return r.URL.Query().Get("all") == "1" }

func (h *Handler) categories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.svc.Categories(r.Context(), all(r))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, contracts.CategoryList{Categories: cats})
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var c contracts.Category
	if !decode(w, r, &c) {
		return
	}
	out, err := h.svc.CreateCategory(r.Context(), c)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handler) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var c contracts.Category
	if !decode(w, r, &c) {
		return
	}
	out, err := h.svc.UpdateCategory(r.Context(), id, c)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteCategory(r.Context(), id); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) products(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := domain.ProductFilter{
		CategorySlug:  q.Get("category"),
		Query:         q.Get("q"),
		IncludeHidden: all(r),
	}
	if raw := q.Get("ids"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil {
				httpx.WriteError(w, http.StatusBadRequest, "bad_request", "ids must be a comma separated list of integers")
				return
			}
			f.IDs = append(f.IDs, id)
		}
	}

	products, err := h.svc.Products(r.Context(), f)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, contracts.ProductList{Products: products})
}

func (h *Handler) product(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.svc.Product(r.Context(), id, all(r))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var p contracts.Product
	if !decode(w, r, &p) {
		return
	}
	out, err := h.svc.CreateProduct(r.Context(), p)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var p contracts.Product
	if !decode(w, r, &p) {
		return
	}
	out, err := h.svc.UpdateProduct(r.Context(), id, p)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteProduct(r.Context(), id); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// upload stores a photo sent as the raw request body.
func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	url, err := h.media.Save(r.Body)
	switch {
	case errors.Is(err, media.ErrTooLarge):
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "too_large", err.Error())
	case errors.Is(err, media.ErrNotAnImage):
		httpx.WriteError(w, http.StatusUnsupportedMediaType, "not_image", err.Error())
	case err != nil:
		h.fail(w, err)
	default:
		httpx.WriteJSON(w, http.StatusCreated, contracts.MediaFile{URL: url})
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := httpx.DecodeJSON(r, v); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return 0, false
	}
	return id, true
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	msg := func(e error) string {
		s := err.Error()
		if i := strings.Index(s, ": "); i >= 0 && errors.Is(err, e) {
			return s[i+2:]
		}
		return s
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "не найдено")
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", msg(domain.ErrInvalidInput))
	case errors.Is(err, domain.ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "conflict", msg(domain.ErrConflict))
	default:
		h.log.Error("catalog request failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}
