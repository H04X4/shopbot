// Package handlers routes Telegram updates: customer messages and receipts,
// admin chat messages (replies, requisites) and admin button presses.
package handlers

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/notifier"
	"shopbot/bot/internal/orderclient"
	"shopbot/bot/internal/share"
	"shopbot/bot/internal/store"
	"shopbot/bot/internal/texts"
	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Options struct {
	WebAppURL         string
	DefaultRequisites string  // fallback when not set in the admin panel
	AdminIDs          []int64 // owners from the environment
	OwnerCode         string  // secret of the "become admin" deep link
	Location          *time.Location
	Share             *share.Builder
}

type Handlers struct {
	log      *slog.Logger
	admin    *adminchat.AdminChat
	store    *store.Store
	orders   *orderclient.Client
	notifier *notifier.Notifier
	tx       *texts.Texts
	opts     Options
}

func New(log *slog.Logger, admin *adminchat.AdminChat, st *store.Store, orders *orderclient.Client,
	ntf *notifier.Notifier, tx *texts.Texts, opts Options) *Handlers {
	return &Handlers{log: log, admin: admin, store: st, orders: orders, notifier: ntf, tx: tx, opts: opts}
}

// Handle is the bot's default handler.
func (h *Handlers) Handle(ctx context.Context, b *bot.Bot, u *models.Update) {
	switch {
	case u.CallbackQuery != nil:
		h.onCallback(ctx, b, u.CallbackQuery)
	case u.Message != nil:
		h.onMessage(ctx, b, u.Message)
	case u.MyChatMember != nil:
		h.onMyChatMember(ctx, u.MyChatMember)
	}
}

func (h *Handlers) onMessage(ctx context.Context, b *bot.Bot, m *models.Message) {
	if m.Chat.ID == h.admin.ChatID() {
		if fromTeam(m) {
			h.onAdminMessage(ctx, b, m)
		}
		return
	}
	if m.From == nil || m.From.IsBot {
		return
	}
	if m.Chat.Type != models.ChatTypePrivate {
		h.onGroupMessage(ctx, b, m)
		return
	}
	h.touch(ctx, m.From)
	// An admin may type requisites in the private chat with the bot.
	if h.tryPendingInput(ctx, b, m, true) {
		return
	}
	h.onCustomerMessage(ctx, b, m)
}

// fromTeam reports whether an admin-chat message was written by a person:
// any member of the chat, or an anonymous admin writing on behalf of the
// group (Telegram then sends it from the service bot @GroupAnonymousBot).
func fromTeam(m *models.Message) bool {
	if m.SenderChat != nil {
		return m.SenderChat.ID == m.Chat.ID
	}
	return m.From != nil && !m.From.IsBot
}

// anonymous reports whether a group admin wrote the message on behalf of the group.
func anonymous(m *models.Message) bool {
	return m.SenderChat != nil && m.SenderChat.ID == m.Chat.ID
}

// touch records the user's activity for the audience statistics.
func (h *Handlers) touch(ctx context.Context, u *models.User) {
	loc := h.opts.Location
	if loc == nil {
		loc = time.UTC
	}
	err := h.store.TouchUser(ctx, store.SeenUser{
		UserID: u.ID, Username: u.Username, FirstName: u.FirstName, LastName: u.LastName,
		LanguageCode: u.LanguageCode, IsPremium: u.IsPremium, Source: "bot",
	}, time.Now().In(loc).Format("2006-01-02"))
	if err != nil {
		h.log.Warn("record user activity", "user_id", u.ID, "err", err)
	}
}

// isStaff reports whether the user may use the admin panel: an owner from
// the environment or an admin added via the panel / owner link.
func (h *Handlers) isStaff(ctx context.Context, userID int64) bool {
	if slices.Contains(h.opts.AdminIDs, userID) {
		return true
	}
	ok, err := h.store.IsAdmin(ctx, userID)
	return err == nil && ok
}

// defaultRequisites returns requisites saved in the panel or from the environment.
func (h *Handlers) defaultRequisites(ctx context.Context) string {
	if v, ok, err := h.store.Setting(ctx, store.SettingDefaultRequisites); err == nil && ok {
		return v
	}
	return h.opts.DefaultRequisites
}

// mayAct reports whether the user may press order buttons in that chat:
// any member of the admin chat, or only shop admins when ADMIN_IDS is set.
// Replying to customers is open to every member of the admin chat.
func (h *Handlers) mayAct(ctx context.Context, userID, chatID int64) bool {
	if chatID != h.admin.ChatID() {
		return false
	}
	return len(h.opts.AdminIDs) == 0 || h.isStaff(ctx, userID)
}

// ---- helpers ----

func reply(ctx context.Context, b *bot.Bot, m *models.Message, text string, kb models.ReplyMarkup) *models.Message {
	sent, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:             m.Chat.ID,
		MessageThreadID:    adminchat.ThreadOf(m),
		Text:               text,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ReplyParameters:    &models.ReplyParameters{MessageID: m.ID, AllowSendingWithoutReply: true},
		ReplyMarkup:        kb,
	})
	if err != nil {
		slog.Warn("reply", "chat_id", m.Chat.ID, "err", err)
		return nil
	}
	return sent
}

// command returns the command name ("start") of a "/start@bot args" message.
func command(text string) (name, args string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	head, rest, _ := strings.Cut(text, " ")
	head = strings.TrimPrefix(head, "/")
	head, _, _ = strings.Cut(head, "@")
	return strings.ToLower(head), strings.TrimSpace(rest)
}

func customerFrom(u *models.User) contracts.Customer {
	return contracts.Customer{
		ID: u.ID, Username: u.Username, FirstName: u.FirstName, LastName: u.LastName, LanguageCode: u.LanguageCode,
	}
}

func apiCode(err error) string {
	var apiErr *httpx.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code
	}
	return ""
}

func hasContent(m *models.Message) bool {
	return m.Text != "" || m.Caption != "" || m.Document != nil || len(m.Photo) > 0 || m.Video != nil ||
		m.Voice != nil || m.Audio != nil || m.Sticker != nil || m.Animation != nil || m.VideoNote != nil ||
		m.Contact != nil || m.Location != nil
}
