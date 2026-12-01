// Package store keeps the bot's own state: customer topics, order cards,
// message links for replies and pending admin inputs.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// ---- customer topics ----

func (s *Store) TopicByUser(ctx context.Context, chatID, userID int64) (int, error) {
	var thread int
	err := s.pool.QueryRow(ctx,
		`SELECT thread_id FROM client_topics WHERE user_id = $1 AND chat_id = $2`, userID, chatID).Scan(&thread)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return thread, err
}

func (s *Store) UserByTopic(ctx context.Context, chatID int64, threadID int) (int64, error) {
	var userID int64
	err := s.pool.QueryRow(ctx,
		`SELECT user_id FROM client_topics WHERE chat_id = $1 AND thread_id = $2`, chatID, threadID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return userID, err
}

func (s *Store) SaveTopic(ctx context.Context, chatID, userID int64, threadID int) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO client_topics (user_id, chat_id, thread_id) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, thread_id = EXCLUDED.thread_id, created_at = now()`,
		userID, chatID, threadID)
	return err
}

func (s *Store) DeleteTopic(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM client_topics WHERE user_id = $1`, userID)
	return err
}

// ---- order cards ----

type Card struct {
	OrderID   int64
	ChatID    int64
	ThreadID  int
	MessageID int
	IsMedia   bool
}

func (s *Store) Card(ctx context.Context, orderID int64) (Card, error) {
	c := Card{OrderID: orderID}
	err := s.pool.QueryRow(ctx,
		`SELECT chat_id, thread_id, message_id, is_media FROM order_cards WHERE order_id = $1`, orderID,
	).Scan(&c.ChatID, &c.ThreadID, &c.MessageID, &c.IsMedia)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

func (s *Store) SaveCard(ctx context.Context, c Card) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO order_cards (order_id, chat_id, thread_id, message_id, is_media) VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (order_id) DO UPDATE SET chat_id = EXCLUDED.chat_id, thread_id = EXCLUDED.thread_id,
			message_id = EXCLUDED.message_id, is_media = EXCLUDED.is_media, updated_at = now()`,
		c.OrderID, c.ChatID, c.ThreadID, c.MessageID, c.IsMedia)
	return err
}

// ---- reply links ----

func (s *Store) SaveLink(ctx context.Context, chatID int64, messageID int, userID int64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO relay_links (chat_id, message_id, user_id) VALUES ($1,$2,$3)
		ON CONFLICT (chat_id, message_id) DO UPDATE SET user_id = EXCLUDED.user_id`,
		chatID, messageID, userID)
	return err
}

func (s *Store) UserByMessage(ctx context.Context, chatID int64, messageID int) (int64, error) {
	var userID int64
	err := s.pool.QueryRow(ctx,
		`SELECT user_id FROM relay_links WHERE chat_id = $1 AND message_id = $2`, chatID, messageID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return userID, err
}

// ---- pending admin input ----

type PendingKind string

const (
	PendingRequisites PendingKind = "requisites"
	PendingReject     PendingKind = "reject"
)

type Pending struct {
	AdminID         int64
	Kind            PendingKind
	OrderID         int64
	ChatID          int64
	ThreadID        int
	PromptMessageID int
	PaymentMinutes  int // chosen payment time, 0 = shop default
	CreatedAt       time.Time
}

// PendingTTL limits how long the bot waits for the admin's input.
const PendingTTL = 15 * time.Minute

func (s *Store) SetPending(ctx context.Context, p Pending) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO pending_inputs (admin_id, kind, order_id, chat_id, thread_id, prompt_message_id, payment_minutes, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7, now())
		ON CONFLICT (admin_id) DO UPDATE SET kind = EXCLUDED.kind, order_id = EXCLUDED.order_id,
			chat_id = EXCLUDED.chat_id, thread_id = EXCLUDED.thread_id,
			prompt_message_id = EXCLUDED.prompt_message_id, payment_minutes = EXCLUDED.payment_minutes,
			created_at = now()`,
		p.AdminID, string(p.Kind), p.OrderID, p.ChatID, p.ThreadID, p.PromptMessageID, p.PaymentMinutes)
	return err
}

// Pending returns the active (not expired) pending input of an admin.
func (s *Store) Pending(ctx context.Context, adminID int64) (Pending, error) {
	p := Pending{AdminID: adminID}
	var kind string
	err := s.pool.QueryRow(ctx, `
		SELECT kind, order_id, chat_id, thread_id, prompt_message_id, payment_minutes, created_at
		FROM pending_inputs WHERE admin_id = $1 AND created_at > $2`,
		adminID, time.Now().Add(-PendingTTL),
	).Scan(&kind, &p.OrderID, &p.ChatID, &p.ThreadID, &p.PromptMessageID, &p.PaymentMinutes, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	p.Kind = PendingKind(kind)
	return p, err
}

// PendingInThread returns the latest active pending input in a chat topic.
// It serves anonymous group admins, whose messages carry no user.
func (s *Store) PendingInThread(ctx context.Context, chatID int64, threadID int) (Pending, error) {
	var (
		p    Pending
		kind string
	)
	err := s.pool.QueryRow(ctx, `
		SELECT admin_id, kind, order_id, chat_id, thread_id, prompt_message_id, payment_minutes, created_at
		FROM pending_inputs WHERE chat_id = $1 AND thread_id = $2 AND created_at > $3
		ORDER BY created_at DESC LIMIT 1`,
		chatID, threadID, time.Now().Add(-PendingTTL),
	).Scan(&p.AdminID, &kind, &p.OrderID, &p.ChatID, &p.ThreadID, &p.PromptMessageID, &p.PaymentMinutes, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	p.Kind = PendingKind(kind)
	return p, err
}

// SetPendingMinutes changes the payment time chosen in the admin's prompt.
func (s *Store) SetPendingMinutes(ctx context.Context, adminID int64, minutes int) error {
	_, err := s.pool.Exec(ctx, `UPDATE pending_inputs SET payment_minutes = $2 WHERE admin_id = $1`, adminID, minutes)
	return err
}

func (s *Store) ClearPending(ctx context.Context, adminID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM pending_inputs WHERE admin_id = $1`, adminID)
	return err
}
