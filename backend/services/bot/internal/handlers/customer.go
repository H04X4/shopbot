package handlers

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/keyboards"
	"shopbot/bot/internal/share"
	"shopbot/pkg/contracts"
)

const maxReceiptSize = 20 << 20 // Telegram bots can download files up to 20 MB

func (h *Handlers) onCustomerMessage(ctx context.Context, b *bot.Bot, m *models.Message) {
	cust := customerFrom(m.From)

	switch cmd, args := command(m.Text); cmd {
	case "start", "help":
		if h.opts.OwnerCode != "" && args == "owner_"+h.opts.OwnerCode {
			h.claimOwner(ctx, b, m)
			return
		}
		if id, ok := share.ParseStartParam(args); ok && h.opts.Share != nil {
			reply(ctx, b, m, h.tx.SharedProduct(), keyboards.OpenShop(h.opts.Share.ProductURL(id), "Открыть товар"))
			return
		}
		reply(ctx, b, m, h.tx.Welcome(cust.FirstName), keyboards.OpenShop(h.opts.WebAppURL, "Открыть каталог"))
		return
	case "orders":
		orders, err := h.orders.ListByCustomer(ctx, cust.ID)
		if err != nil {
			h.log.Error("list orders", "user_id", cust.ID, "err", err)
			reply(ctx, b, m, h.tx.ClientTryLater(), nil)
			return
		}
		reply(ctx, b, m, h.tx.ClientOrders(orders), keyboards.OpenShop(h.opts.WebAppURL, "Открыть магазин"))
		return
	}

	switch {
	case m.Document != nil && isPDF(m.Document):
		h.onReceipt(ctx, b, m, cust)
		return
	case m.Document != nil || len(m.Photo) > 0:
		// Screenshots and other files are not accepted as receipts.
		waiting, err := h.orders.ListByCustomer(ctx, cust.ID, contracts.StatusAwaitingPayment)
		if err == nil && len(waiting) > 0 {
			reply(ctx, b, m, h.tx.ClientNeedPDF(), nil)
			return
		}
	}

	if !hasContent(m) {
		return
	}
	// "Взять номер из Telegram" in the profile sends the customer's own
	// contact to the bot; it fills the form and is not a message for managers.
	if m.Contact != nil && m.Contact.UserID == m.From.ID {
		return
	}
	if err := h.admin.CopyFromCustomer(ctx, cust, m.Chat.ID, m.ID); err != nil {
		if errors.Is(err, adminchat.ErrNoChat) {
			h.log.Warn("customer message not relayed: admin chat is not connected", "user_id", cust.ID)
			if h.isStaff(ctx, cust.ID) {
				reply(ctx, b, m, h.tx.AdminConnectHint(), keyboards.OpenShop(h.opts.WebAppURL, "Открыть управление"))
			} else {
				reply(ctx, b, m, h.tx.ClientNoManager(), keyboards.OpenShop(h.opts.WebAppURL, "Открыть каталог"))
			}
			return
		}
		h.log.Error("relay customer message", "user_id", cust.ID, "err", err)
		reply(ctx, b, m, h.tx.ClientTryLater(), nil)
	}
}

func (h *Handlers) onReceipt(ctx context.Context, b *bot.Bot, m *models.Message, cust contracts.Customer) {
	if m.Document.FileSize > maxReceiptSize {
		reply(ctx, b, m, h.tx.ClientFileTooBig(), nil)
		return
	}

	orders, err := h.orders.ListByCustomer(ctx, cust.ID, contracts.StatusAwaitingPayment, contracts.StatusPaymentReview)
	if err != nil {
		h.log.Error("list orders for receipt", "user_id", cust.ID, "err", err)
		reply(ctx, b, m, h.tx.ClientTryLater(), nil)
		return
	}

	// The newest order awaiting payment wins, unless the caption names a code.
	var target, inReview *contracts.Order
	caption := strings.ToUpper(m.Caption)
	for i := range orders {
		o := &orders[i]
		switch o.Status {
		case contracts.StatusAwaitingPayment:
			if caption != "" && strings.Contains(caption, o.Code) {
				target = o
			} else if target == nil {
				target = o
			}
		case contracts.StatusPaymentReview:
			if inReview == nil {
				inReview = o
			}
		}
	}

	if target == nil {
		if inReview != nil {
			reply(ctx, b, m, h.tx.ClientReceiptAlreadyInReview(*inReview), nil)
			return
		}
		reply(ctx, b, m, h.tx.ClientNoPaymentExpected(), nil)
		if err := h.admin.CopyFromCustomer(ctx, cust, m.Chat.ID, m.ID); err != nil {
			h.log.Error("relay receipt", "user_id", cust.ID, "err", err)
		}
		return
	}

	_, err = h.orders.SubmitReceipt(ctx, target.ID, contracts.SubmitReceiptRequest{
		CustomerID: cust.ID,
		FileID:     m.Document.FileID,
		FileName:   m.Document.FileName,
	})
	switch apiCode(err) {
	case "":
		if err != nil {
			h.log.Error("submit receipt", "order_id", target.ID, "err", err)
			reply(ctx, b, m, h.tx.ClientTryLater(), nil)
		}
		// Success: the customer is notified by the "receipt submitted" event.
	case "payment_expired":
		reply(ctx, b, m, h.tx.ClientReceiptTooLate(*target), nil)
	default:
		h.log.Warn("submit receipt rejected", "order_id", target.ID, "err", err)
		reply(ctx, b, m, h.tx.ClientTryLater(), nil)
	}
}

func isPDF(d *models.Document) bool {
	return d.MimeType == "application/pdf" || strings.EqualFold(filepath.Ext(d.FileName), ".pdf")
}
