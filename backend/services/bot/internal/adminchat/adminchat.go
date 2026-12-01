// Package adminchat sends messages to the admin chat. In a forum supergroup
// every customer gets a personal topic; in a regular chat messages go to the
// main thread and replies are matched by message links.
package adminchat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"shopbot/bot/internal/store"
	"shopbot/bot/internal/texts"
	"shopbot/pkg/contracts"
)

// Forum topic icon colors allowed by Telegram.
var topicColors = []int{0x6FB9F0, 0xFFD67E, 0xCB86DB, 0x8EEE98, 0xFF93B2, 0xFB6F5F}

// ErrNoChat is returned while no admin chat is connected.
var ErrNoChat = errors.New("admin chat is not connected")

// ErrConnect explains why a chat cannot become the admin chat.
var ErrConnect = errors.New("cannot connect chat")

// ChatInfo describes the connected admin chat and the bot's rights there.
type ChatInfo struct {
	ChatID          int64  `json:"chat_id"`
	Title           string `json:"title"`
	Type            string `json:"type"`
	IsForum         bool   `json:"is_forum"`
	BotIsAdmin      bool   `json:"bot_is_admin"`
	CanManageTopics bool   `json:"can_manage_topics"`
}

type AdminChat struct {
	log   *slog.Logger
	b     *bot.Bot
	store *store.Store

	state sync.RWMutex
	info  ChatInfo

	mu    sync.Mutex
	locks map[int64]*sync.Mutex // per customer: avoid creating two topics at once
}

func New(log *slog.Logger, b *bot.Bot, st *store.Store) *AdminChat {
	return &AdminChat{log: log, b: b, store: st, locks: map[int64]*sync.Mutex{}}
}

// Load restores the admin chat: the one connected from the admin panel, or
// the ADMIN_CHAT_ID fallback from the environment.
func (a *AdminChat) Load(ctx context.Context, fallback int64) {
	id := fallback
	if v, ok, err := a.store.Setting(ctx, store.SettingAdminChat); err == nil && ok {
		id, _ = strconv.ParseInt(v, 10, 64)
	}
	if id == 0 {
		a.log.Warn("admin chat is not connected: open the Mini App → Управление → Чат администраторов")
		return
	}
	info, err := a.inspect(ctx, id)
	if err != nil {
		a.log.Warn("cannot read admin chat: add the bot to the chat and make it an admin", "chat_id", id, "err", err)
		info = ChatInfo{ChatID: id}
	}
	a.set(info)
	a.log.Info("admin chat", "chat_id", info.ChatID, "title", info.Title, "forum_topics", info.IsForum)
}

// inspect reads chat details and the bot's rights in it.
func (a *AdminChat) inspect(ctx context.Context, id int64) (ChatInfo, error) {
	chat, err := a.b.GetChat(ctx, &bot.GetChatParams{ChatID: id})
	if err != nil {
		return ChatInfo{}, err
	}
	info := ChatInfo{ChatID: chat.ID, Title: chat.Title, Type: string(chat.Type), IsForum: chat.IsForum}
	if chat.Type == models.ChatTypePrivate {
		info.Title = strings.TrimSpace(chat.FirstName + " " + chat.LastName)
		info.BotIsAdmin = true
		return info, nil
	}
	m, err := a.b.GetChatMember(ctx, &bot.GetChatMemberParams{ChatID: id, UserID: a.b.ID()})
	if err == nil && m.Type == models.ChatMemberTypeAdministrator && m.Administrator != nil {
		info.BotIsAdmin = true
		info.CanManageTopics = m.Administrator.CanManageTopics
	}
	return info, nil
}

// Connect validates a chat and makes it the admin chat.
func (a *AdminChat) Connect(ctx context.Context, id int64) (ChatInfo, error) {
	info, err := a.inspect(ctx, id)
	if err != nil {
		return info, fmt.Errorf("%w: бот не состоит в этом чате — сначала добавьте его", ErrConnect)
	}
	if info.Type == string(models.ChatTypeChannel) {
		return info, fmt.Errorf("%w: каналы не поддерживаются, нужна группа", ErrConnect)
	}
	if info.Type != string(models.ChatTypePrivate) && !info.BotIsAdmin {
		return info, fmt.Errorf("%w: сделайте бота администратором группы", ErrConnect)
	}
	if info.IsForum && !info.CanManageTopics {
		return info, fmt.Errorf("%w: дайте боту право «Управление темами»", ErrConnect)
	}
	if err := a.store.SetSetting(ctx, store.SettingAdminChat, strconv.FormatInt(info.ChatID, 10)); err != nil {
		return info, err
	}
	a.set(info)
	if info.Type != string(models.ChatTypePrivate) {
		_ = a.store.UpsertChat(ctx, store.KnownChat{
			ChatID: info.ChatID, Title: info.Title, Type: info.Type, IsForum: info.IsForum,
			BotStatus: string(models.ChatMemberTypeAdministrator), CanManageTopics: info.CanManageTopics,
		})
	}
	a.log.Info("admin chat connected", "chat_id", info.ChatID, "title", info.Title, "forum_topics", info.IsForum)
	return info, nil
}

// Disconnect stops sending orders to the admin chat.
func (a *AdminChat) Disconnect(ctx context.Context) error {
	if err := a.store.SetSetting(ctx, store.SettingAdminChat, "0"); err != nil {
		return err
	}
	a.set(ChatInfo{})
	return nil
}

// Refresh re-reads the rights of the connected chat (e.g. after a rights change).
func (a *AdminChat) Refresh(ctx context.Context) ChatInfo {
	cur := a.Info()
	if cur.ChatID == 0 {
		return cur
	}
	if info, err := a.inspect(ctx, cur.ChatID); err == nil {
		a.set(info)
		return info
	}
	return cur
}

func (a *AdminChat) set(info ChatInfo) {
	a.state.Lock()
	a.info = info
	a.state.Unlock()
}

func (a *AdminChat) Info() ChatInfo {
	a.state.RLock()
	defer a.state.RUnlock()
	return a.info
}

func (a *AdminChat) ChatID() int64 { return a.Info().ChatID }
func (a *AdminChat) IsForum() bool { return a.Info().IsForum }

// ThreadOf returns the topic of a message (0 for the main thread).
func ThreadOf(m *models.Message) int {
	if m.IsTopicMessage {
		return m.MessageThreadID
	}
	return 0
}

func (a *AdminChat) userLock(userID int64) *sync.Mutex {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.locks[userID]
	if !ok {
		l = &sync.Mutex{}
		a.locks[userID] = l
	}
	return l
}

// Thread returns the customer's topic, creating it on first use.
// It returns 0 when the admin chat has no topics.
func (a *AdminChat) Thread(ctx context.Context, c contracts.Customer) (int, error) {
	if !a.IsForum() {
		return 0, nil
	}
	l := a.userLock(c.ID)
	l.Lock()
	defer l.Unlock()

	thread, err := a.store.TopicByUser(ctx, a.ChatID(), c.ID)
	if err == nil {
		return thread, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return 0, err
	}

	topic, err := a.b.CreateForumTopic(ctx, &bot.CreateForumTopicParams{
		ChatID:    a.ChatID(),
		Name:      texts.TopicName(c),
		IconColor: topicColors[int(c.ID%int64(len(topicColors)))],
	})
	if err != nil {
		return 0, fmt.Errorf("create topic: %w", err)
	}
	if err := a.store.SaveTopic(ctx, a.ChatID(), c.ID, topic.MessageThreadID); err != nil {
		return 0, err
	}
	a.log.Info("customer topic created", "user_id", c.ID, "thread_id", topic.MessageThreadID)
	return topic.MessageThreadID, nil
}

// UserByThread finds the customer that owns a topic.
func (a *AdminChat) UserByThread(ctx context.Context, thread int) (int64, error) {
	return a.store.UserByTopic(ctx, a.ChatID(), thread)
}

// UserByMessage finds the customer linked to an admin-chat message.
func (a *AdminChat) UserByMessage(ctx context.Context, messageID int) (int64, error) {
	return a.store.UserByMessage(ctx, a.ChatID(), messageID)
}

// withTopic runs send in the customer's topic. If the topic was deleted or
// closed by an admin it is recreated/reopened and send is retried once.
func (a *AdminChat) withTopic(ctx context.Context, c contracts.Customer, send func(thread int) (int, error)) (int, int, error) {
	if a.ChatID() == 0 {
		return 0, 0, ErrNoChat
	}
	thread, err := a.Thread(ctx, c)
	if err != nil {
		return 0, 0, err
	}
	msgID, err := send(thread)
	if err == nil || thread == 0 {
		return thread, msgID, err
	}

	desc := strings.ToLower(err.Error())
	switch {
	case strings.Contains(desc, "topic_closed"):
		if _, rerr := a.b.ReopenForumTopic(ctx, &bot.ReopenForumTopicParams{ChatID: a.ChatID(), MessageThreadID: thread}); rerr != nil {
			return thread, 0, err
		}
	case strings.Contains(desc, "thread not found"), strings.Contains(desc, "topic_deleted"), strings.Contains(desc, "topic_id_invalid"):
		_ = a.store.DeleteTopic(ctx, c.ID)
		if thread, err = a.Thread(ctx, c); err != nil {
			return 0, 0, err
		}
	default:
		return thread, 0, err
	}
	msgID, err = send(thread)
	return thread, msgID, err
}

// SendText posts an HTML message about the customer and remembers the link.
func (a *AdminChat) SendText(ctx context.Context, c contracts.Customer, text string, kb models.ReplyMarkup) (Sent, error) {
	thread, msgID, err := a.withTopic(ctx, c, func(thread int) (int, error) {
		m, err := a.b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:             a.ChatID(),
			MessageThreadID:    thread,
			Text:               text,
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
			ReplyMarkup:        kb,
		})
		if err != nil {
			return 0, err
		}
		return m.ID, nil
	})
	if err != nil {
		return Sent{}, err
	}
	a.Link(ctx, msgID, c.ID)
	return Sent{ChatID: a.ChatID(), ThreadID: thread, MessageID: msgID}, nil
}

// SendDocument posts a file (e.g. a receipt) with an HTML caption.
func (a *AdminChat) SendDocument(ctx context.Context, c contracts.Customer, fileID, caption string, kb models.ReplyMarkup) (Sent, error) {
	thread, msgID, err := a.withTopic(ctx, c, func(thread int) (int, error) {
		m, err := a.b.SendDocument(ctx, &bot.SendDocumentParams{
			ChatID:          a.ChatID(),
			MessageThreadID: thread,
			Document:        &models.InputFileString{Data: fileID},
			Caption:         caption,
			ParseMode:       models.ParseModeHTML,
			ReplyMarkup:     kb,
		})
		if err != nil {
			return 0, err
		}
		return m.ID, nil
	})
	if err != nil {
		return Sent{}, err
	}
	a.Link(ctx, msgID, c.ID)
	return Sent{ChatID: a.ChatID(), ThreadID: thread, MessageID: msgID}, nil
}

// CopyFromCustomer relays a customer's message into the admin chat.
func (a *AdminChat) CopyFromCustomer(ctx context.Context, c contracts.Customer, fromChatID int64, messageID int) error {
	_, msgID, err := a.withTopic(ctx, c, func(thread int) (int, error) {
		if a.IsForum() {
			id, err := a.b.CopyMessage(ctx, &bot.CopyMessageParams{
				ChatID: a.ChatID(), MessageThreadID: thread, FromChatID: fromChatID, MessageID: messageID,
			})
			if err != nil {
				return 0, err
			}
			return id.ID, nil
		}
		// Without topics a forward shows who wrote the message.
		m, err := a.b.ForwardMessage(ctx, &bot.ForwardMessageParams{
			ChatID: a.ChatID(), FromChatID: fromChatID, MessageID: messageID,
		})
		if err != nil {
			return 0, err
		}
		return m.ID, nil
	})
	if err != nil {
		return err
	}
	a.Link(ctx, msgID, c.ID)
	return nil
}

// Link ties an admin-chat message to a customer, so replies to it are relayed to them.
func (a *AdminChat) Link(ctx context.Context, messageID int, userID int64) {
	if err := a.store.SaveLink(ctx, a.ChatID(), messageID, userID); err != nil {
		a.log.Warn("save relay link", "err", err)
	}
}

// Sent identifies a message posted to the admin chat.
type Sent struct {
	ChatID    int64
	ThreadID  int
	MessageID int
}
