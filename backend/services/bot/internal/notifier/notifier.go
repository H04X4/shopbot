// Package notifier turns order events from the bus into Telegram messages:
// notifications for the customer and an always up-to-date order card for admins.
package notifier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/keyboards"
	"shopbot/bot/internal/store"
	"shopbot/bot/internal/texts"
	"shopbot/pkg/contracts"
	"shopbot/pkg/events"
)

type Notifier struct {
	log       *slog.Logger
	b         *bot.Bot
	admin     *adminchat.AdminChat
	store     *store.Store
	tx        *texts.Texts
	webAppURL string
}

func New(log *slog.Logger, b *bot.Bot, admin *adminchat.AdminChat, st *store.Store, tx *texts.Texts, webAppURL string) *Notifier {
	return &Notifier{log: log, b: b, admin: admin, store: st, tx: tx, webAppURL: webAppURL}
}

// Handle processes one order event. Admin-side failures are returned so the
// event is redelivered; customer-side failures are only logged (the customer
// may have blocked the bot, which must not stall the queue).
func (n *Notifier) Handle(ctx context.Context, subject string, data []byte) error {
	var evt contracts.OrderEvent
	if err := json.Unmarshal(data, &evt); err != nil {
		return fmt.Errorf("%w: decode %s: %v", events.ErrPermanent, subject, err)
	}
	o := evt.Order
	n.log.Info("order event", "type", evt.Type, "order_id", o.ID, "code", o.Code, "status", o.Status)

	switch evt.Type {
	case contracts.EventOrderCreated:
		if _, err := n.store.Card(ctx, o.ID); err == nil {
			return nil // already handled (redelivery)
		}
		if err := n.PostCard(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientOrderCreated(o))

	case contracts.EventRequisitesSent:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientRequisites(o))

	case contracts.EventReceiptSubmitted:
		if err := n.postReceipt(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientReceiptReceived(o))

	case contracts.EventPaymentApproved:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientPaid(o))

	case contracts.EventPaymentRejected:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientRejected(o, evt.Reason))

	case contracts.EventOrderCancelled:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		if evt.Actor == contracts.ActorClient {
			n.adminNote(ctx, o, n.tx.AdminNoteCancelledByClient(o))
		}
		n.toCustomer(ctx, o, n.tx.ClientCancelled(o, evt.Actor, evt.Reason))

	case contracts.EventOrderExpired:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		n.adminNote(ctx, o, n.tx.AdminNoteExpired(o))
		n.toCustomer(ctx, o, n.tx.ClientExpired(o))

	case contracts.EventOrderCompleted:
		if err := n.RefreshCard(ctx, o); err != nil {
			return err
		}
		n.toCustomer(ctx, o, n.tx.ClientCompleted(o))

	default:
		n.log.Warn("unknown event type", "type", evt.Type)
	}
	return nil
}

// PostCard sends a fresh order card to the admin chat and makes it the
// active one (the previous card loses its buttons).
func (n *Notifier) PostCard(ctx context.Context, o contracts.Order) error {
	if n.admin.ChatID() == 0 {
		n.log.Warn("admin chat is not connected, order card skipped", "order_id", o.ID)
		return nil
	}
	prev, prevErr := n.store.Card(ctx, o.ID)

	sent, err := n.admin.SendText(ctx, o.Customer, n.tx.AdminCard(o), keyboards.AdminCard(o))
	if err != nil {
		return fmt.Errorf("post card: %w", err)
	}
	if err := n.store.SaveCard(ctx, store.Card{
		OrderID: o.ID, ChatID: sent.ChatID, ThreadID: sent.ThreadID, MessageID: sent.MessageID,
	}); err != nil {
		return err
	}
	if prevErr == nil {
		n.stripKeyboard(ctx, prev)
	}
	return nil
}

// RefreshCard re-renders the active card in place.
func (n *Notifier) RefreshCard(ctx context.Context, o contracts.Order) error {
	if n.admin.ChatID() == 0 {
		return nil
	}
	card, err := n.store.Card(ctx, o.ID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && card.ChatID != n.admin.ChatID()) {
		return n.PostCard(ctx, o) // no card yet, or the admin chat was switched
	}
	if err != nil {
		return err
	}

	kb := keyboards.AdminCard(o)
	if card.IsMedia {
		_, err = n.b.EditMessageCaption(ctx, &bot.EditMessageCaptionParams{
			ChatID: card.ChatID, MessageID: card.MessageID,
			Caption: n.tx.AdminCaption(o), ParseMode: models.ParseModeHTML, ReplyMarkup: kb,
		})
	} else {
		_, err = n.b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID: card.ChatID, MessageID: card.MessageID,
			Text: n.tx.AdminCard(o), ParseMode: models.ParseModeHTML, ReplyMarkup: kb,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		})
	}
	switch {
	case err == nil, isNotModified(err):
		return nil
	case isMessageGone(err):
		return n.PostCard(ctx, o)
	default:
		return fmt.Errorf("refresh card: %w", err)
	}
}

// postReceipt posts the PDF receipt with the review buttons as the new card.
func (n *Notifier) postReceipt(ctx context.Context, o contracts.Order) error {
	if o.Receipt == nil || n.admin.ChatID() == 0 {
		return n.RefreshCard(ctx, o)
	}
	prev, prevErr := n.store.Card(ctx, o.ID)
	if prevErr == nil && prev.IsMedia && prev.ChatID == n.admin.ChatID() {
		// Redelivery: the receipt card was already posted, just refresh it.
		if err := n.RefreshCard(ctx, o); err == nil {
			return nil
		}
	}

	sent, err := n.admin.SendDocument(ctx, o.Customer, o.Receipt.FileID, n.tx.AdminCaption(o), keyboards.AdminCard(o))
	if err != nil {
		return fmt.Errorf("post receipt: %w", err)
	}
	if err := n.store.SaveCard(ctx, store.Card{
		OrderID: o.ID, ChatID: sent.ChatID, ThreadID: sent.ThreadID, MessageID: sent.MessageID, IsMedia: true,
	}); err != nil {
		return err
	}
	if prevErr == nil {
		n.stripKeyboard(ctx, prev)
	}
	return nil
}

func (n *Notifier) stripKeyboard(ctx context.Context, c store.Card) {
	_, err := n.b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
		ChatID: c.ChatID, MessageID: c.MessageID, ReplyMarkup: keyboards.Empty(),
	})
	if err != nil && !isNotModified(err) && !isMessageGone(err) {
		n.log.Warn("strip old card keyboard", "order_id", c.OrderID, "err", err)
	}
}

func (n *Notifier) adminNote(ctx context.Context, o contracts.Order, text string) {
	if _, err := n.admin.SendText(ctx, o.Customer, text, nil); err != nil && !errors.Is(err, adminchat.ErrNoChat) {
		n.log.Warn("admin note", "order_id", o.ID, "err", err)
	}
}

func (n *Notifier) toCustomer(ctx context.Context, o contracts.Order, text string) {
	_, err := n.b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:             o.Customer.ID,
		Text:               text,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		ReplyMarkup:        keyboards.OpenOrder(n.webAppURL, o.ID),
	})
	if err != nil {
		n.log.Warn("notify customer", "order_id", o.ID, "user_id", o.Customer.ID, "err", err)
	}
}

func isNotModified(err error) bool {
	return err != nil && strings.Contains(err.Error(), "message is not modified")
}

func isMessageGone(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "message to edit not found") ||
		strings.Contains(s, "message can't be edited") ||
		strings.Contains(s, "MESSAGE_ID_INVALID")
}
