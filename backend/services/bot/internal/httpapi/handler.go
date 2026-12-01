// Package httpapi is the bot's internal API for the admin panel: shop
// administrators, the admin chat connection and bot-side settings.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/share"
	"shopbot/bot/internal/store"
	"shopbot/bot/internal/texts"
	"shopbot/pkg/httpx"
)

type Options struct {
	Owners            []int64 // ADMIN_IDS from the environment
	DefaultRequisites string  // env fallback
	Me                *models.User
	Location          *time.Location // shop time zone for user statistics
	Share             *share.Builder
}

type Handler struct {
	log   *slog.Logger
	b     *bot.Bot
	admin *adminchat.AdminChat
	store *store.Store
	tx    *texts.Texts
	opts  Options
}

func New(log *slog.Logger, b *bot.Bot, admin *adminchat.AdminChat, st *store.Store, tx *texts.Texts, opts Options) *Handler {
	return &Handler{log: log, b: b, admin: admin, store: st, tx: tx, opts: opts}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	httpx.Health(mux)
	mux.HandleFunc("GET /v1/info", h.info)
	mux.HandleFunc("GET /v1/admins", h.listAdmins)
	mux.HandleFunc("POST /v1/admins", h.addAdmin)
	mux.HandleFunc("DELETE /v1/admins/{id}", h.removeAdmin)
	mux.HandleFunc("GET /v1/admin-chat", h.getChat)
	mux.HandleFunc("PUT /v1/admin-chat", h.connectChat)
	mux.HandleFunc("DELETE /v1/admin-chat", h.disconnectChat)
	mux.HandleFunc("GET /v1/settings", h.getSettings)
	mux.HandleFunc("PUT /v1/settings", h.putSettings)
	mux.HandleFunc("POST /v1/users/seen", h.userSeen)
	mux.HandleFunc("GET /v1/users/stats", h.userStats)
	mux.HandleFunc("POST /v1/share/product", h.shareProduct)
	return mux
}

type infoResponse struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

func (h *Handler) info(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, infoResponse{ID: h.opts.Me.ID, Username: h.opts.Me.Username, FirstName: h.opts.Me.FirstName})
}

// ---- admins ----

type adminsResponse struct {
	Owners []int64       `json:"owners"`
	Admins []store.Admin `json:"admins"`
}

func (h *Handler) listAdmins(w http.ResponseWriter, r *http.Request) {
	admins, err := h.store.Admins(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	owners := h.opts.Owners
	if owners == nil {
		owners = []int64{}
	}
	httpx.WriteJSON(w, http.StatusOK, adminsResponse{Owners: owners, Admins: admins})
}

func (h *Handler) addAdmin(w http.ResponseWriter, r *http.Request) {
	var a store.Admin
	if err := httpx.DecodeJSON(r, &a); err != nil || a.UserID <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "укажите Telegram ID пользователя")
		return
	}
	// Fill the name from Telegram when the user has talked to the bot.
	if a.Username == "" && a.FirstName == "" {
		if chat, err := h.b.GetChat(r.Context(), &bot.GetChatParams{ChatID: a.UserID}); err == nil {
			a.Username, a.FirstName = chat.Username, chat.FirstName
		}
	}
	if err := h.store.AddAdmin(r.Context(), a); err != nil {
		h.fail(w, err)
		return
	}
	h.log.Info("admin added", "user_id", a.UserID, "by", a.AddedBy)
	h.listAdmins(w, r)
}

func (h *Handler) removeAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid id")
		return
	}
	if slices.Contains(h.opts.Owners, id) {
		httpx.WriteError(w, http.StatusConflict, "owner", "владелец указан в настройках сервера (ADMIN_IDS) и не удаляется")
		return
	}
	if err := h.store.RemoveAdmin(r.Context(), id); err != nil {
		h.fail(w, err)
		return
	}
	h.listAdmins(w, r)
}

// ---- admin chat ----

type chatResponse struct {
	Connected  *adminchat.ChatInfo `json:"connected"`
	Candidates []store.KnownChat   `json:"candidates"`
}

func (h *Handler) chatState(ctx context.Context) (chatResponse, error) {
	var resp chatResponse
	if info := h.admin.Refresh(ctx); info.ChatID != 0 {
		resp.Connected = &info
	}
	chats, err := h.store.Chats(ctx)
	if err != nil {
		return resp, err
	}
	resp.Candidates = chats
	return resp, nil
}

func (h *Handler) getChat(w http.ResponseWriter, r *http.Request) {
	resp, err := h.chatState(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) connectChat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ChatID int64 `json:"chat_id"`
	}
	if err := httpx.DecodeJSON(r, &body); err != nil || body.ChatID == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "chat_id is required")
		return
	}
	info, err := h.admin.Connect(r.Context(), body.ChatID)
	if err != nil {
		if errors.Is(err, adminchat.ErrConnect) {
			msg := strings.TrimPrefix(err.Error(), adminchat.ErrConnect.Error()+": ")
			httpx.WriteError(w, http.StatusUnprocessableEntity, "cannot_connect", msg)
			return
		}
		h.fail(w, err)
		return
	}
	_, _ = h.b.SendMessage(r.Context(), &bot.SendMessageParams{
		ChatID: info.ChatID, Text: h.tx.AdminChatConnected(info.IsForum), ParseMode: models.ParseModeHTML,
	})
	h.getChat(w, r)
}

func (h *Handler) disconnectChat(w http.ResponseWriter, r *http.Request) {
	if err := h.admin.Disconnect(r.Context()); err != nil {
		h.fail(w, err)
		return
	}
	h.getChat(w, r)
}

// ---- settings ----

type settings struct {
	DefaultRequisites string `json:"default_requisites"`
}

func (h *Handler) currentSettings(ctx context.Context) (settings, error) {
	v, ok, err := h.store.Setting(ctx, store.SettingDefaultRequisites)
	if err != nil {
		return settings{}, err
	}
	if !ok {
		v = h.opts.DefaultRequisites
	}
	return settings{DefaultRequisites: v}, nil
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.currentSettings(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) putSettings(w http.ResponseWriter, r *http.Request) {
	var body settings
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	body.DefaultRequisites = strings.TrimSpace(body.DefaultRequisites)
	if utf8.RuneCountInString(body.DefaultRequisites) > 2000 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "реквизиты слишком длинные")
		return
	}
	if err := h.store.SetSetting(r.Context(), store.SettingDefaultRequisites, body.DefaultRequisites); err != nil {
		h.fail(w, err)
		return
	}
	h.getSettings(w, r)
}

// ---- users ----

// userSeen records that a user opened the Mini App (called by the gateway).
func (h *Handler) userSeen(w http.ResponseWriter, r *http.Request) {
	var u store.SeenUser
	if err := httpx.DecodeJSON(r, &u); err != nil || u.UserID <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "user_id is required")
		return
	}
	if u.Source == "" {
		u.Source = "app"
	}
	day := time.Now().In(h.opts.Location).Format("2006-01-02")
	if err := h.store.TouchUser(r.Context(), u, day); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) userStats(w http.ResponseWriter, r *http.Request) {
	now := time.Now().In(h.opts.Location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, h.opts.Location)
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days < 7 || days > 90 {
		days = 14
	}
	st, err := h.store.UserStats(r.Context(), today, h.opts.Location.String(), days)
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, st)
}

// ---- share ----

type shareRequest struct {
	UserID  int64         `json:"user_id"`
	Product share.Product `json:"product"`
}

type shareResponse struct {
	PreparedID string `json:"prepared_id"`
	Link       string `json:"link"`
}

// shareProduct prepares a product card the user can send to any chat via
// Telegram.WebApp.shareMessage (Bot API 8.0).
func (h *Handler) shareProduct(w http.ResponseWriter, r *http.Request) {
	var req shareRequest
	if err := httpx.DecodeJSON(r, &req); err != nil || req.UserID <= 0 || req.Product.ID <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "user_id and product are required")
		return
	}
	resp := shareResponse{Link: h.opts.Share.Link(req.Product.ID)}
	msg, err := h.b.SavePreparedInlineMessage(r.Context(), &bot.SavePreparedInlineMessageParams{
		UserID:            req.UserID,
		Result:            h.opts.Share.Result(req.Product),
		AllowUserChats:    true,
		AllowBotChats:     true,
		AllowGroupChats:   true,
		AllowChannelChats: true,
	})
	if err != nil {
		// The Mini App falls back to a plain link share.
		h.log.Warn("prepare shared product", "product_id", req.Product.ID, "err", err)
	} else {
		resp.PreparedID = msg.ID
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	h.log.Error("bot api request failed", "err", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal", "internal error")
}
