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
)

// claimOwner grants admin rights to whoever opens t.me/<bot>?start=owner_<code>.
func (h *Handlers) claimOwner(ctx context.Context, b *bot.Bot, m *models.Message) {
	err := h.store.AddAdmin(ctx, store.Admin{
		UserID: m.From.ID, Username: m.From.Username, FirstName: m.From.FirstName, AddedBy: m.From.ID,
	})
	if err != nil {
		h.log.Error("claim owner", "user_id", m.From.ID, "err", err)
		reply(ctx, b, m, h.tx.ClientTryLater(), nil)
		return
	}
	h.log.Info("admin granted via owner link", "user_id", m.From.ID, "username", m.From.Username)
	reply(ctx, b, m, h.tx.AdminGranted(m.From.ID), keyboards.OpenShop(h.opts.WebAppURL, "Открыть панель управления"))
}

// onGroupMessage handles commands in groups other than the admin chat:
// /connect (or /start connect after adding the bot via the panel link)
// makes the group the admin chat.
func (h *Handlers) onGroupMessage(ctx context.Context, b *bot.Bot, m *models.Message) {
	cmd, args := command(m.Text)
	if cmd != "connect" && !(cmd == "start" && strings.HasPrefix(args, "connect")) {
		return
	}
	if !h.isStaff(ctx, m.From.ID) {
		reply(ctx, b, m, "Подключить чат может только администратор магазина.", nil)
		return
	}
	info, err := h.admin.Connect(ctx, m.Chat.ID)
	if err != nil {
		msg := "Не получилось подключить чат."
		if errors.Is(err, adminchat.ErrConnect) {
			msg = "Не получилось подключить чат: " + strings.TrimPrefix(err.Error(), adminchat.ErrConnect.Error()+": ")
		}
		reply(ctx, b, m, msg, nil)
		return
	}
	reply(ctx, b, m, h.tx.AdminChatConnected(info.IsForum), nil)
}

// onMyChatMember remembers groups the bot is added to (candidates for the
// admin chat) and forgets the ones it leaves.
func (h *Handlers) onMyChatMember(ctx context.Context, u *models.ChatMemberUpdated) {
	if u.Chat.Type != models.ChatTypeGroup && u.Chat.Type != models.ChatTypeSupergroup {
		return
	}
	status := u.NewChatMember.Type
	if status == models.ChatMemberTypeLeft || status == models.ChatMemberTypeBanned {
		_ = h.store.DeleteChat(ctx, u.Chat.ID)
		if h.admin.ChatID() == u.Chat.ID {
			h.log.Warn("bot was removed from the admin chat", "chat_id", u.Chat.ID)
		}
		return
	}
	c := store.KnownChat{
		ChatID:    u.Chat.ID,
		Title:     u.Chat.Title,
		Type:      string(u.Chat.Type),
		IsForum:   u.Chat.IsForum,
		BotStatus: string(status),
	}
	if a := u.NewChatMember.Administrator; a != nil {
		c.CanManageTopics = a.CanManageTopics
	}
	if err := h.store.UpsertChat(ctx, c); err != nil {
		h.log.Warn("save known chat", "err", err)
	}
	if h.admin.ChatID() == u.Chat.ID {
		h.admin.Refresh(ctx)
	}
	h.log.Info("bot membership changed", "chat_id", c.ChatID, "title", c.Title, "status", c.BotStatus)
}
