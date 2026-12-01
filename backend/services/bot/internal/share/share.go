// Package share builds product links and the rich product card a customer
// sends to a chat from the Mini App ("Поделиться").
package share

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/texts"
)

// Product is what the gateway sends about the shared product.
type Product struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Subtitle string `json:"subtitle,omitempty"`
	Price    int64  `json:"price"`
	OldPrice int64  `json:"old_price,omitempty"`
	Image    string `json:"image,omitempty"` // /media/... or https URL
}

type Builder struct {
	botUsername string
	mainApp     bool // the bot has a Main Mini App: t.me/bot?startapp= opens it directly
	webAppURL   string
	shopName    string
}

func New(botUsername string, mainApp bool, webAppURL, shopName string) *Builder {
	return &Builder{botUsername: botUsername, mainApp: mainApp, webAppURL: strings.TrimRight(webAppURL, "/"), shopName: shopName}
}

// StartParam is the deep-link parameter that points at a product.
func StartParam(productID int64) string { return "p_" + strconv.FormatInt(productID, 10) }

// ParseStartParam extracts the product id from "p_123".
func ParseStartParam(s string) (int64, bool) {
	id, err := strconv.ParseInt(strings.TrimPrefix(s, "p_"), 10, 64)
	return id, strings.HasPrefix(s, "p_") && err == nil && id > 0
}

// Link opens the Mini App on the product: directly when the bot has a Main
// Mini App, otherwise through the bot chat (/start p_123 → "Открыть товар").
func (b *Builder) Link(productID int64) string {
	if b.mainApp {
		return fmt.Sprintf("https://t.me/%s?startapp=%s", b.botUsername, StartParam(productID))
	}
	return fmt.Sprintf("https://t.me/%s?start=%s", b.botUsername, StartParam(productID))
}

// ProductURL opens the Mini App on a product from a web_app button.
func (b *Builder) ProductURL(productID int64) string {
	return fmt.Sprintf("%s/?product=%d", b.webAppURL, productID)
}

// Result is the card shown in the chat: photo + caption, or text when the
// product has no photo, with an "Открыть товар" button.
func (b *Builder) Result(p Product) models.InlineQueryResult {
	caption := b.caption(p)
	kb := &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: "Открыть товар", URL: b.Link(p.ID)}},
	}}
	id := fmt.Sprintf("p%d-%d", p.ID, time.Now().UnixNano())

	if img := b.absolute(p.Image); img != "" {
		return &models.InlineQueryResultPhoto{
			ID: id, PhotoURL: img, ThumbnailURL: img, Title: p.Name,
			Caption: caption, ParseMode: models.ParseModeHTML, ReplyMarkup: kb,
		}
	}
	return &models.InlineQueryResultArticle{
		ID: id, Title: p.Name, Description: texts.Money(p.Price, "RUB"), ReplyMarkup: kb,
		InputMessageContent: &models.InputTextMessageContent{
			MessageText: caption, ParseMode: models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: boolPtr(true)},
		},
	}
}

func (b *Builder) caption(p Product) string {
	var s strings.Builder
	fmt.Fprintf(&s, "<b>%s</b>\n", html.EscapeString(p.Name))
	if p.Subtitle != "" {
		fmt.Fprintf(&s, "%s\n", html.EscapeString(p.Subtitle))
	}
	fmt.Fprintf(&s, "\n<b>%s</b>", texts.Money(p.Price, "RUB"))
	if p.OldPrice > p.Price {
		fmt.Fprintf(&s, "  <s>%s</s>", texts.Money(p.OldPrice, "RUB"))
	}
	fmt.Fprintf(&s, "\n\n%s в Telegram — нажмите «Открыть товар».", html.EscapeString(b.shopName))
	return s.String()
}

// absolute turns /media/... into a public URL Telegram can download.
func (b *Builder) absolute(img string) string {
	switch {
	case strings.HasPrefix(img, "https://"):
		return img
	case strings.HasPrefix(img, "/media/") && strings.HasPrefix(b.webAppURL, "https://"):
		return b.webAppURL + img
	}
	return ""
}

func boolPtr(v bool) *bool { return &v }

// HasMainWebApp asks Telegram whether the bot has a Main Mini App (the field
// is not in the bot library yet, so getMe is read directly).
func HasMainWebApp(ctx context.Context, apiURL, token string) bool {
	if apiURL == "" {
		apiURL = "https://api.telegram.org"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL+"/bot"+token+"/getMe", nil)
	if err != nil {
		return false
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var out struct {
		Result struct {
			HasMainWebApp bool `json:"has_main_web_app"`
		} `json:"result"`
	}
	if json.NewDecoder(resp.Body).Decode(&out) != nil {
		return false
	}
	return out.Result.HasMainWebApp
}
