package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---- admins ----

type Admin struct {
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username,omitempty"`
	FirstName string    `json:"first_name,omitempty"`
	AddedBy   int64     `json:"added_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) Admins(ctx context.Context) ([]Admin, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, username, first_name, added_by, created_at FROM admins ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Admin{}
	for rows.Next() {
		var a Admin
		if err := rows.Scan(&a.UserID, &a.Username, &a.FirstName, &a.AddedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) AddAdmin(ctx context.Context, a Admin) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO admins (user_id, username, first_name, added_by) VALUES ($1,$2,$3,$4)
		ON CONFLICT (user_id) DO UPDATE SET
			username = COALESCE(NULLIF(EXCLUDED.username, ''), admins.username),
			first_name = COALESCE(NULLIF(EXCLUDED.first_name, ''), admins.first_name)`,
		a.UserID, a.Username, a.FirstName, a.AddedBy)
	return err
}

func (s *Store) RemoveAdmin(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM admins WHERE user_id = $1`, userID)
	return err
}

func (s *Store) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM admins WHERE user_id = $1)`, userID).Scan(&ok)
	return ok, err
}

// ---- settings ----

const (
	SettingAdminChat         = "admin_chat_id"
	SettingDefaultRequisites = "default_requisites"
)

// Setting returns a stored value; ok is false when it was never set.
func (s *Store) Setting(ctx context.Context, key string) (value string, ok bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return value, err == nil, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, key, value)
	return err
}

// ---- known chats ----

type KnownChat struct {
	ChatID          int64     `json:"chat_id"`
	Title           string    `json:"title"`
	Type            string    `json:"type"`
	IsForum         bool      `json:"is_forum"`
	BotStatus       string    `json:"bot_status"`
	CanManageTopics bool      `json:"can_manage_topics"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (s *Store) UpsertChat(ctx context.Context, c KnownChat) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO known_chats (chat_id, title, type, is_forum, bot_status, can_manage_topics)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (chat_id) DO UPDATE SET title = EXCLUDED.title, type = EXCLUDED.type,
			is_forum = EXCLUDED.is_forum, bot_status = EXCLUDED.bot_status,
			can_manage_topics = EXCLUDED.can_manage_topics, updated_at = now()`,
		c.ChatID, c.Title, c.Type, c.IsForum, c.BotStatus, c.CanManageTopics)
	return err
}

func (s *Store) DeleteChat(ctx context.Context, chatID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM known_chats WHERE chat_id = $1`, chatID)
	return err
}

func (s *Store) Chats(ctx context.Context) ([]KnownChat, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT chat_id, title, type, is_forum, bot_status, can_manage_topics, updated_at
		FROM known_chats ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []KnownChat{}
	for rows.Next() {
		var c KnownChat
		if err := rows.Scan(&c.ChatID, &c.Title, &c.Type, &c.IsForum, &c.BotStatus, &c.CanManageTopics, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
