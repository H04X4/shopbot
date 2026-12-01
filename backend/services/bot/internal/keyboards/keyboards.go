// Package keyboards builds inline keyboards and parses their callback data.
package keyboards

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/go-telegram/bot/models"

	"shopbot/pkg/contracts"
)

// Callback actions. Callback data looks like "o:<action>:<order id>".
const (
	ActSendRequisites    = "req"
	ActDefaultRequisites = "reqd"
	ActCancelAsk         = "cx"
	ActCancelConfirm     = "cxy"
	ActBack              = "back"
	ActApprove           = "ok"
	ActRejectAsk         = "rej"
	ActRejectNoReason    = "rejn"
	ActComplete          = "done"
	ActAbortInput        = "abort"
	ActTTL15             = "t15"
	ActTTL30             = "t30"
)

// PaymentChoices are the payment times offered when sending requisites.
var PaymentChoices = []struct {
	Minutes int
	Action  string
}{{15, ActTTL15}, {30, ActTTL30}}

// CallbackPrefix is shared by every order callback.
const CallbackPrefix = "o:"

// Button styles supported by Telegram clients.
const (
	stylePrimary = "primary"
	styleSuccess = "success"
	styleDanger  = "danger"
)

func data(action string, orderID int64) string {
	return fmt.Sprintf("%s%s:%d", CallbackPrefix, action, orderID)
}

// Parse splits callback data into action and order id.
func Parse(s string) (action string, orderID int64, ok bool) {
	parts := strings.Split(strings.TrimPrefix(s, CallbackPrefix), ":")
	if len(parts) != 2 {
		return "", 0, false
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", 0, false
	}
	return parts[0], id, true
}

func btn(text, action string, orderID int64, style string) models.InlineKeyboardButton {
	return models.InlineKeyboardButton{Text: text, CallbackData: data(action, orderID), Style: style}
}

// Empty removes an inline keyboard from a message.
func Empty() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{}}
}

// AdminCard returns the action buttons for the order's current status.
func AdminCard(o contracts.Order) *models.InlineKeyboardMarkup {
	id := o.ID
	cancel := []models.InlineKeyboardButton{btn("Отменить заказ", ActCancelAsk, id, styleDanger)}

	var rows [][]models.InlineKeyboardButton
	switch o.Status {
	case contracts.StatusAwaitingRequisites:
		rows = [][]models.InlineKeyboardButton{
			{btn("Отправить реквизиты", ActSendRequisites, id, stylePrimary)},
			cancel,
		}
	case contracts.StatusAwaitingPayment:
		rows = [][]models.InlineKeyboardButton{
			{btn("Изменить реквизиты", ActSendRequisites, id, "")},
			cancel,
		}
	case contracts.StatusPaymentReview:
		rows = [][]models.InlineKeyboardButton{
			{btn("Подтвердить оплату", ActApprove, id, styleSuccess)},
			{btn("Чек не подходит", ActRejectAsk, id, "")},
			cancel,
		}
	case contracts.StatusPaid:
		rows = [][]models.InlineKeyboardButton{
			{btn("Заказ выполнен", ActComplete, id, styleSuccess)},
			cancel,
		}
	default:
		return Empty()
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

// CancelConfirm asks for a confirmation before cancelling.
func CancelConfirm(orderID int64) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{btn("Да, отменить заказ", ActCancelConfirm, orderID, styleDanger)},
		{btn("← Назад", ActBack, orderID, "")},
	}}
}

// RequisitesPrompt is attached to the "type requisites" prompt. The chosen
// payment time is highlighted.
func RequisitesPrompt(orderID int64, hasDefault bool, minutes int) *models.InlineKeyboardMarkup {
	var times []models.InlineKeyboardButton
	for _, c := range PaymentChoices {
		style := ""
		if c.Minutes == minutes {
			style = stylePrimary
		}
		times = append(times, btn(fmt.Sprintf("%d минут", c.Minutes), c.Action, orderID, style))
	}
	rows := [][]models.InlineKeyboardButton{times}
	if hasDefault {
		rows = append(rows, []models.InlineKeyboardButton{btn("Отправить реквизиты по умолчанию", ActDefaultRequisites, orderID, styleSuccess)})
	}
	rows = append(rows, []models.InlineKeyboardButton{btn("Отмена", ActAbortInput, orderID, "")})
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

// RejectPrompt is attached to the "type reject reason" prompt.
func RejectPrompt(orderID int64) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{btn("Без причины", ActRejectNoReason, orderID, "")},
		{btn("Отмена", ActAbortInput, orderID, "")},
	}}
}

// OpenShop is the Mini App button for the customer.
func OpenShop(webAppURL, text string) models.ReplyMarkup {
	if webAppURL == "" {
		return nil
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: text, WebApp: &models.WebAppInfo{URL: webAppURL}}},
	}}
}

// OpenOrder opens the Mini App on the order page.
func OpenOrder(webAppURL string, orderID int64) models.ReplyMarkup {
	if webAppURL == "" {
		return nil
	}
	return OpenShop(fmt.Sprintf("%s/?order=%d", webAppURL, orderID), "Открыть заказ")
}
