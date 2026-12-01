// Command bot is the Telegram side of the shop: it notifies customers and
// admins about order events and relays the conversation between them.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	_ "time/tzdata" // embed time zones: the runtime image has none

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/adminchat"
	"shopbot/bot/internal/config"
	"shopbot/bot/internal/handlers"
	"shopbot/bot/internal/httpapi"
	"shopbot/bot/internal/notifier"
	"shopbot/bot/internal/orderclient"
	"shopbot/bot/internal/share"
	"shopbot/bot/internal/store"
	"shopbot/bot/internal/texts"
	"shopbot/bot/migrations"
	"shopbot/pkg/events"
	"shopbot/pkg/httpx"
	"shopbot/pkg/logger"
	"shopbot/pkg/postgres"
)

func main() {
	log := logger.New("bot")

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, log, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, log, pool, migrations.FS); err != nil {
		log.Error("migrations", "err", err)
		os.Exit(1)
	}

	var h *handlers.Handlers
	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, u *models.Update) { h.Handle(ctx, b, u) }),
		bot.WithErrorsHandler(func(err error) { log.Warn("telegram", "err", err) }),
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "callback_query", "my_chat_member"}),
	}
	if cfg.TelegramAPI != "" {
		opts = append(opts, bot.WithServerURL(cfg.TelegramAPI))
	}
	b, err := bot.New(cfg.BotToken, opts...)
	if err != nil {
		log.Error("telegram bot init (check BOT_TOKEN)", "err", err)
		os.Exit(1)
	}

	st := store.New(pool)
	tx := texts.New(cfg.Location, cfg.TZLabel, cfg.ShopName)
	orders := orderclient.New(cfg.OrderURL, cfg.InternalToken)

	me, err := b.GetMe(ctx)
	if err != nil {
		log.Error("telegram getMe", "err", err)
		os.Exit(1)
	}

	mainApp := share.HasMainWebApp(ctx, cfg.TelegramAPI, cfg.BotToken)
	shareBuilder := share.New(me.Username, mainApp, cfg.WebAppURL, cfg.ShopName)
	log.Info("product sharing", "main_mini_app", mainApp, "example_link", shareBuilder.Link(1))

	admin := adminchat.New(log, b, st)
	admin.Load(ctx, cfg.AdminChatID)

	ntf := notifier.New(log, b, admin, st, tx, cfg.WebAppURL)
	h = handlers.New(log, admin, st, orders, ntf, tx, handlers.Options{
		Location:          cfg.Location,
		WebAppURL:         cfg.WebAppURL,
		DefaultRequisites: cfg.DefaultRequisites,
		AdminIDs:          cfg.AdminIDs,
		OwnerCode:         cfg.OwnerCode,
		Share:             shareBuilder,
	})

	setupBot(ctx, log, b, cfg)
	if cfg.OwnerCode != "" {
		log.Info("owner link: open it to become a shop admin", "url", "https://t.me/"+me.Username+"?start=owner_"+cfg.OwnerCode)
	}

	bus, err := events.Connect(ctx, log, cfg.NatsURL, "bot-service")
	if err != nil {
		log.Error("nats", "err", err)
		os.Exit(1)
	}
	defer bus.Close()
	if err := bus.EnsureOrdersStream(ctx); err != nil {
		log.Error("nats stream", "err", err)
		os.Exit(1)
	}

	api := httpapi.New(log, b, admin, st, tx, httpapi.Options{
		Owners: cfg.AdminIDs, DefaultRequisites: cfg.DefaultRequisites, Me: me, Location: cfg.Location, Share: shareBuilder,
	})
	handler := httpx.Chain(api.Routes(), httpx.Recover(log), httpx.Logging(log), httpx.InternalAuth(cfg.InternalToken))

	var wg sync.WaitGroup
	wg.Go(func() {
		if err := httpx.Serve(ctx, log, cfg.HTTPAddr, handler); err != nil {
			log.Error("http server", "err", err)
			stop()
		}
	})
	wg.Go(func() {
		if err := bus.Consume(ctx, "bot-notifier", ntf.Handle); err != nil {
			log.Error("event consumer stopped", "err", err)
			stop()
		}
	})

	log.Info("bot started")
	b.Start(ctx)
	wg.Wait()
}

// setupBot registers commands and the Mini App menu button.
func setupBot(ctx context.Context, log *slog.Logger, b *bot.Bot, cfg config.Config) {
	if _, err := b.SetMyCommands(ctx, &bot.SetMyCommandsParams{
		Scope: &models.BotCommandScopeAllPrivateChats{},
		Commands: []models.BotCommand{
			{Command: "start", Description: "Открыть магазин"},
			{Command: "orders", Description: "Мои заказы"},
		},
	}); err != nil {
		log.Warn("set private commands", "err", err)
	}
	if _, err := b.SetMyCommands(ctx, &bot.SetMyCommandsParams{
		Scope: &models.BotCommandScopeAllGroupChats{},
		Commands: []models.BotCommand{
			{Command: "connect", Description: "Подключить этот чат для заказов"},
			{Command: "order", Description: "Карточка заказа: /order КОД"},
			{Command: "cancel", Description: "Отменить ввод реквизитов"},
			{Command: "help", Description: "Как работать с заказами"},
		},
	}); err != nil {
		log.Warn("set group commands", "err", err)
	}

	if !strings.HasPrefix(cfg.WebAppURL, "https://") {
		log.Warn("WEBAPP_URL must be a public https URL, the menu button was not set", "url", cfg.WebAppURL)
		return
	}
	if _, err := b.SetChatMenuButton(ctx, &bot.SetChatMenuButtonParams{
		MenuButton: models.MenuButtonWebApp{
			Type:   models.MenuButtonTypeWebApp,
			Text:   "Магазин",
			WebApp: models.WebAppInfo{URL: cfg.WebAppURL},
		},
	}); err != nil {
		log.Warn("set menu button", "err", err)
	}
}
