package handlers

import (
	"context"
	"fmt"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/keyboards"
	"shopbot/bot/internal/store"
	"shopbot/pkg/contracts"
)

func (h *Handlers) onCallback(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery) {
	msg := cq.Message.Message
	action, orderID, ok := keyboards.Parse(cq.Data)
	if !ok || msg == nil {
		answer(ctx, b, cq, "", false)
		return
	}
	if !h.mayAct(ctx, cq.From.ID, msg.Chat.ID) {
		answer(ctx, b, cq, "Недостаточно прав для этого действия", true)
		return
	}
	adminID := cq.From.ID

	switch action {
	case keyboards.ActSendRequisites:
		o, ok := h.loadOrder(ctx, b, cq, orderID)
		if !ok {
			return
		}
		if o.Status != contracts.StatusAwaitingRequisites && o.Status != contracts.StatusAwaitingPayment {
			h.staleCard(ctx, b, cq, o)
			return
		}
		hasDefault := h.defaultRequisites(ctx) != ""
		minutes := h.orders.PaymentMinutes(ctx)
		h.askInput(ctx, b, cq, msg, store.Pending{Kind: store.PendingRequisites, OrderID: o.ID, PaymentMinutes: minutes},
			h.tx.AdminPromptRequisites(o, hasDefault, minutes), keyboards.RequisitesPrompt(o.ID, hasDefault, minutes))
		answer(ctx, b, cq, "Напишите реквизиты следующим сообщением", false)

	case keyboards.ActTTL15, keyboards.ActTTL30:
		minutes := 15
		if action == keyboards.ActTTL30 {
			minutes = 30
		}
		p, err := h.store.Pending(ctx, adminID)
		if err != nil || p.OrderID != orderID || p.Kind != store.PendingRequisites {
			answer(ctx, b, cq, "Нажмите «Отправить реквизиты» в карточке заказа ещё раз", true)
			return
		}
		o, ok := h.loadOrder(ctx, b, cq, orderID)
		if !ok {
			return
		}
		_ = h.store.SetPendingMinutes(ctx, adminID, minutes)
		hasDefault := h.defaultRequisites(ctx) != ""
		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID: msg.Chat.ID, MessageID: msg.ID, ParseMode: models.ParseModeHTML,
			Text:        h.tx.AdminPromptRequisites(o, hasDefault, minutes),
			ReplyMarkup: keyboards.RequisitesPrompt(o.ID, hasDefault, minutes),
		})
		answer(ctx, b, cq, fmt.Sprintf("На оплату — %d минут", minutes), false)

	case keyboards.ActDefaultRequisites:
		requisites := h.defaultRequisites(ctx)
		if requisites == "" {
			answer(ctx, b, cq, "Реквизиты по умолчанию не настроены", true)
			return
		}
		minutes := 0
		if p, err := h.store.Pending(ctx, adminID); err == nil && p.OrderID == orderID {
			minutes = p.PaymentMinutes
		}
		o, err := h.orders.SendRequisites(ctx, orderID, requisites, adminID, minutes)
		if err != nil {
			h.actionFailed(ctx, b, cq, orderID, err)
			return
		}
		_ = h.store.ClearPending(ctx, adminID)
		editText(ctx, b, msg, h.tx.AdminRequisitesSent(o))
		answer(ctx, b, cq, "Реквизиты отправлены", false)

	case keyboards.ActAbortInput:
		_ = h.store.ClearPending(ctx, adminID)
		if _, err := b.DeleteMessage(ctx, &bot.DeleteMessageParams{ChatID: msg.Chat.ID, MessageID: msg.ID}); err != nil {
			editText(ctx, b, msg, h.tx.AdminPromptCancelled())
		}
		answer(ctx, b, cq, "Отменено", false)

	case keyboards.ActCancelAsk:
		editMarkup(ctx, b, msg, keyboards.CancelConfirm(orderID))
		answer(ctx, b, cq, "", false)

	case keyboards.ActBack:
		o, ok := h.loadOrder(ctx, b, cq, orderID)
		if !ok {
			return
		}
		editMarkup(ctx, b, msg, keyboards.AdminCard(o))
		answer(ctx, b, cq, "", false)

	case keyboards.ActCancelConfirm:
		if _, err := h.orders.CancelByAdmin(ctx, orderID, adminID, ""); err != nil {
			h.actionFailed(ctx, b, cq, orderID, err)
			return
		}
		answer(ctx, b, cq, "Заказ отменён", false)

	case keyboards.ActApprove:
		if _, err := h.orders.Approve(ctx, orderID, adminID); err != nil {
			h.actionFailed(ctx, b, cq, orderID, err)
			return
		}
		answer(ctx, b, cq, "Оплата подтверждена", false)

	case keyboards.ActRejectAsk:
		o, ok := h.loadOrder(ctx, b, cq, orderID)
		if !ok {
			return
		}
		if o.Status != contracts.StatusPaymentReview {
			h.staleCard(ctx, b, cq, o)
			return
		}
		h.askInput(ctx, b, cq, msg, store.Pending{Kind: store.PendingReject, OrderID: o.ID}, h.tx.AdminPromptReject(o), keyboards.RejectPrompt(o.ID))
		answer(ctx, b, cq, "Напишите причину следующим сообщением", false)

	case keyboards.ActRejectNoReason:
		o, err := h.orders.Reject(ctx, orderID, adminID, "")
		if err != nil {
			h.actionFailed(ctx, b, cq, orderID, err)
			return
		}
		_ = h.store.ClearPending(ctx, adminID)
		editText(ctx, b, msg, h.tx.AdminRejectSent(o))
		answer(ctx, b, cq, "Покупатель попросит новый чек", false)

	case keyboards.ActComplete:
		if _, err := h.orders.Complete(ctx, orderID, adminID); err != nil {
			h.actionFailed(ctx, b, cq, orderID, err)
			return
		}
		answer(ctx, b, cq, "Заказ выполнен", false)

	default:
		answer(ctx, b, cq, "", false)
	}
}

// askInput posts a prompt under the card and waits for the admin's next message.
func (h *Handlers) askInput(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, card *models.Message,
	p store.Pending, text string, kb models.ReplyMarkup) {
	prompt, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:          card.Chat.ID,
		MessageThreadID: adminchat.ThreadOf(card),
		Text:            text,
		ParseMode:       models.ParseModeHTML,
		ReplyParameters: &models.ReplyParameters{MessageID: card.ID, AllowSendingWithoutReply: true},
		ReplyMarkup:     kb,
	})
	promptID := 0
	if err == nil {
		promptID = prompt.ID
	} else {
		h.log.Warn("send prompt", "err", err)
	}
	p.AdminID = cq.From.ID
	p.ChatID = card.Chat.ID
	p.ThreadID = adminchat.ThreadOf(card)
	p.PromptMessageID = promptID
	if err := h.store.SetPending(ctx, p); err != nil {
		h.log.Error("save pending input", "err", err)
	}
}

func (h *Handlers) loadOrder(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, id int64) (contracts.Order, bool) {
	o, err := h.orders.Get(ctx, id)
	if err != nil {
		answer(ctx, b, cq, "Не получилось: "+describe(err), true)
		return o, false
	}
	return o, true
}

// staleCard tells the admin the card is outdated and re-renders it.
func (h *Handlers) staleCard(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, o contracts.Order) {
	answer(ctx, b, cq, "Статус заказа уже: "+o.Status.Label(), true)
	if err := h.notifier.RefreshCard(ctx, o); err != nil {
		h.log.Warn("refresh stale card", "order_id", o.ID, "err", err)
	}
}

func (h *Handlers) actionFailed(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, orderID int64, err error) {
	h.log.Warn("admin action failed", "order_id", orderID, "data", cq.Data, "err", err)
	if apiCode(err) == "invalid_transition" {
		if o, gerr := h.orders.Get(ctx, orderID); gerr == nil {
			h.staleCard(ctx, b, cq, o)
			return
		}
	}
	answer(ctx, b, cq, "Не получилось: "+describe(err), true)
}

func answer(ctx context.Context, b *bot.Bot, cq *models.CallbackQuery, text string, alert bool) {
	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: cq.ID, Text: text, ShowAlert: alert,
	})
}

func editMarkup(ctx context.Context, b *bot.Bot, m *models.Message, kb *models.InlineKeyboardMarkup) {
	_, _ = b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
		ChatID: m.Chat.ID, MessageID: m.ID, ReplyMarkup: kb,
	})
}

func editText(ctx context.Context, b *bot.Bot, m *models.Message, text string) {
	_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID: m.Chat.ID, MessageID: m.ID, Text: text,
		ParseMode: models.ParseModeHTML, ReplyMarkup: keyboards.Empty(),
	})
}
