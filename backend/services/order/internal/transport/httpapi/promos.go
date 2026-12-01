package httpapi

import (
	"net/http"
	"strconv"

	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

// adminID is passed by the gateway for audit.
func adminID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.URL.Query().Get("admin_id"), 10, 64)
	return id
}

func (h *Handler) checkPromo(w http.ResponseWriter, r *http.Request) {
	var req contracts.PromoCheckRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	res, err := h.svc.CheckPromo(r.Context(), req)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) promoOffers(w http.ResponseWriter, r *http.Request) {
	customerID, _ := strconv.ParseInt(r.URL.Query().Get("customer_id"), 10, 64)
	offers, err := h.svc.Offers(r.Context(), customerID)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"offers": offers})
}

func (h *Handler) listPromos(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListPromos(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) createPromo(w http.ResponseWriter, r *http.Request) {
	var p contracts.Promo
	if err := httpx.DecodeJSON(r, &p); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	created, err := h.svc.CreatePromo(r.Context(), p, adminID(r))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) generatePromos(w http.ResponseWriter, r *http.Request) {
	var req contracts.PromoBatchRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	created, err := h.svc.GeneratePromos(r.Context(), req, adminID(r))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"promos": created})
}

func (h *Handler) getPromo(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.svc.GetPromo(r.Context(), id)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) updatePromo(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var p contracts.Promo
	if err := httpx.DecodeJSON(r, &p); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	updated, err := h.svc.UpdatePromo(r.Context(), id, p)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) deletePromo(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeletePromo(r.Context(), id); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) batchPromos(w http.ResponseWriter, r *http.Request) {
	promos, err := h.svc.PromosInBatch(r.Context(), r.PathValue("batch"))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"promos": promos})
}

func (h *Handler) deleteBatch(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.DeleteBatch(r.Context(), r.PathValue("batch")); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
