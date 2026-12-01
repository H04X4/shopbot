package handlers

import (
	"context"
	"errors"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/keyboards"
	"shopbot/bot/internal/store"
	"shopbot/pkg/contracts"
)

// onAdminMessage handles every message in the admin chat.
func (h *Handlers) onAdminMessage(ctx context.Context, b *bot.Bot, m *models.Message) {
	switch cmd, args := command(m.Text); cmd {
	case "":
	case "start", "help":
		reply(ctx, b, m, h.tx.AdminHelp(h.admin.IsForum()), nil)
		return
	case "order":
		h.showOrder(ctx, b, m, args)
		return
	case "cancel":
		if !h.tryPendingInput(ctx, b, m, false) {
			reply(ctx, b, m, h.tx.AdminPromptCancelled(), nil)
		}
		return
	default:
		return // unknown commands are never relayed to customers
	}

	// Requisites or a reject reason typed after pressing the button; the
	// button itself is checked against mayAct.
	if h.tryPendingInput(ctx, b, m, false) {
		return
	}
	if !hasContent(m) {
		return
	}
	if body := strings.TrimSpace(m.Text + m.Caption); strings.HasPrefix(body, "//") {
		return // internal note
	}

	// Any member of the admin chat may answer the customer, not only shop admins.
	userID := h.recipientOf(ctx, m)
	if userID == 0 {
		return
	}
	_, err := b.CopyMessage(ctx, &bot.CopyMessageParams{
		ChatID: userID, FromChatID: m.Chat.ID, MessageID: m.ID,
	})
	if err != nil {
		h.log.Warn("relay admin message", "user_id", userID, "err", err)
		reply(ctx, b, m, h.tx.AdminDeliveryFailed(), nil)
		return
	}
	h.admin.Link(ctx, m.ID, userID) // a reply to this answer reaches the customer too
	h.react(ctx, b, m, "👌")
}

// recipientOf finds the customer an admin message is addressed to: the owner
// of the topic, or the author of the message the admin replied to.
func (h *Handlers) recipientOf(ctx context.Context, m *models.Message) int64 {
	if thread := adminchat.ThreadOf(m); thread != 0 {
		if id, err := h.admin.UserByThread(ctx, thread); err == nil {
			return id
		}
	}
	if m.ReplyToMessage != nil {
		if id, err := h.admin.UserByMessage(ctx, m.ReplyToMessage.ID); err == nil {
			return id
		}
	}
	return 0
}

// tryPendingInput consumes a message as requisites / reject reason when the
// admin was asked for it. It returns true when the message was consumed.
func (h *Handlers) tryPendingInput(ctx context.Context, b *bot.Bot, m *models.Message, private bool) bool {
	p, err := h.pendingOf(ctx, m, private)
	if err != nil {
		return false
	}
	if !private && (m.Chat.ID != p.ChatID || adminchat.ThreadOf(m) != p.ThreadID) {
		return false
	}

	text := strings.TrimSpace(m.Text)
	if cmd, _ := command(text); cmd != "" {
		if cmd != "cancel" {
			return false
		}
		_ = h.store.ClearPending(ctx, p.AdminID)
		h.closePrompt(ctx, b, p, h.tx.AdminPromptCancelled())
		if private {
			reply(ctx, b, m, h.tx.AdminPromptCancelled(), nil)
		}
		return true
	}
	if text == "" {
		reply(ctx, b, m, h.tx.AdminNeedText(), nil)
		return true
	}

	var (
		o    contracts.Order
		done string
	)
	switch p.Kind {
	case store.PendingRequisites:
		o, err = h.orders.SendRequisites(ctx, p.OrderID, text, p.AdminID, p.PaymentMinutes)
		if err == nil {
			done = h.tx.AdminRequisitesSent(o)
		}
	case store.PendingReject:
		o, err = h.orders.Reject(ctx, p.OrderID, p.AdminID, text)
		if err == nil {
			done = h.tx.AdminRejectSent(o)
		}
	default:
		_ = h.store.ClearPending(ctx, p.AdminID)
		return false
	}

	if err != nil {
		h.log.Warn("pending input failed", "kind", p.Kind, "order_id", p.OrderID, "err", err)
		if apiCode(err) == "invalid_transition" || apiCode(err) == "not_found" {
			_ = h.store.ClearPending(ctx, p.AdminID)
			h.closePrompt(ctx, b, p, "Статус заказа уже изменился — действие отменено.")
			reply(ctx, b, m, "Статус заказа уже изменился — действие отменено.", nil)
			return true
		}
		reply(ctx, b, m, "Не получилось: "+describe(err), nil)
		return true
	}

	_ = h.store.ClearPending(ctx, p.AdminID)
	h.closePrompt(ctx, b, p, done)
	if private {
		reply(ctx, b, m, done, nil)
	}
	return true
}

// pendingOf finds the input the bot waits for from the message author. An
// anonymous admin has no user id, so the latest prompt in that topic is used.
func (h *Handlers) pendingOf(ctx context.Context, m *models.Message, private bool) (store.Pending, error) {
	if !private && anonymous(m) {
		return h.store.PendingInThread(ctx, m.Chat.ID, adminchat.ThreadOf(m))
	}
	return h.store.Pending(ctx, m.From.ID)
}

// closePrompt replaces the "please type ..." prompt with a result line.
func (h *Handlers) closePrompt(ctx context.Context, b *bot.Bot, p store.Pending, text string) {
	if p.PromptMessageID == 0 {
		return
	}
	_, err := b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID: p.ChatID, MessageID: p.PromptMessageID, Text: text,
		ParseMode: models.ParseModeHTML, ReplyMarkup: keyboards.Empty(),
	})
	if err != nil {
		h.log.Debug("close prompt", "err", err)
	}
}

// showOrder re-posts the card of an order: /order K7F2QX
func (h *Handlers) showOrder(ctx context.Context, b *bot.Bot, m *models.Message, code string) {
	if code == "" {
		reply(ctx, b, m, "Укажите код заказа: <code>/order K7F2QX</code>", nil)
		return
	}
	o, err := h.orders.GetByCode(ctx, strings.ToUpper(strings.TrimPrefix(code, "#")))
	if err != nil {
		if apiCode(err) == "not_found" {
			reply(ctx, b, m, "Заказ не найден.", nil)
			return
		}
		reply(ctx, b, m, "Не получилось: "+describe(err), nil)
		return
	}
	if err := h.notifier.PostCard(ctx, o); err != nil {
		reply(ctx, b, m, "Не получилось: "+describe(err), nil)
		return
	}
	if h.admin.IsForum() {
		if thread, err := h.admin.Thread(ctx, o.Customer); err == nil && thread != adminchat.ThreadOf(m) {
			reply(ctx, b, m, "Карточка заказа #"+o.Code+" отправлена в топик покупателя.", nil)
		}
	}
}

func (h *Handlers) react(ctx context.Context, b *bot.Bot, m *models.Message, emoji string) {
	_, err := b.SetMessageReaction(ctx, &bot.SetMessageReactionParams{
		ChatID:    m.Chat.ID,
		MessageID: m.ID,
		Reaction: []models.ReactionType{{
			Type:              models.ReactionTypeTypeEmoji,
			ReactionTypeEmoji: &models.ReactionTypeEmoji{Type: models.ReactionTypeTypeEmoji, Emoji: emoji},
		}},
	})
	if err != nil {
		h.log.Debug("set reaction", "err", err)
	}
}

func describe(err error) string {
	switch apiCode(err) {
	case "invalid_transition":
		return "статус заказа уже изменился."
	case "not_found":
		return "заказ не найден."
	case "bad_request":
		return "проверьте введённые данные."
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "сервис заказов не ответил вовремя, попробуйте ещё раз."
	}
	return "сервис заказов недоступен, попробуйте ещё раз."
}
