package config

import (
	"fmt"
	"strings"
	"time"

	"shopbot/pkg/env"
)

type Config struct {
	BotToken      string
	TelegramAPI   string  // optional custom Bot API server (e.g. a local telegram-bot-api)
	AdminChatID   int64   // fallback admin chat; normally connected from the Mini App admin panel
	AdminIDs      []int64 // owners: always admins; if set, only they may press buttons in the admin chat
	OwnerCode     string  // secret for the link t.me/<bot>?start=owner_<code> that grants admin rights
	HTTPAddr      string  // internal API used by the gateway (admin panel)
	WebAppURL     string  // public HTTPS URL of the Mini App
	ShopName      string
	OrderURL      string
	InternalToken string
	NatsURL       string
	DatabaseURL   string
	Location      *time.Location
	TZLabel       string // shown next to deadlines, e.g. "МСК"

	// DefaultRequisites is offered as a one-tap option when sending requisites.
	DefaultRequisites string
}

func Load() (Config, error) {
	token, err := env.Required("BOT_TOKEN")
	if err != nil {
		return Config{}, err
	}
	dsn, err := env.Required("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	adminChat := env.Int64("ADMIN_CHAT_ID", 0)

	tzName := env.String("TIMEZONE", "Europe/Moscow")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return Config{}, fmt.Errorf("TIMEZONE: %w", err)
	}
	tzLabel := env.String("TIMEZONE_LABEL", "")
	if tzLabel == "" && tzName == "Europe/Moscow" {
		tzLabel = "МСК"
	}

	return Config{
		BotToken:          token,
		TelegramAPI:       strings.TrimRight(env.String("TELEGRAM_API_URL", ""), "/"),
		AdminChatID:       adminChat,
		AdminIDs:          env.Int64List("ADMIN_IDS"),
		OwnerCode:         env.String("OWNER_SETUP_CODE", ""),
		HTTPAddr:          env.String("HTTP_ADDR", ":8083"),
		WebAppURL:         strings.TrimRight(env.String("WEBAPP_URL", ""), "/"),
		ShopName:          env.String("SHOP_NAME", "Магазин"),
		OrderURL:          env.String("ORDER_URL", "http://localhost:8082"),
		InternalToken:     env.String("INTERNAL_TOKEN", ""),
		NatsURL:           env.String("NATS_URL", "nats://localhost:4222"),
		DatabaseURL:       dsn,
		Location:          loc,
		TZLabel:           tzLabel,
		DefaultRequisites: strings.TrimSpace(env.Multiline("DEFAULT_REQUISITES", "")),
	}, nil
}
