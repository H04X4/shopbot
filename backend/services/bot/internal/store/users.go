package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// SeenUser is a Telegram user that opened the Mini App or wrote to the bot.
type SeenUser struct {
	UserID       int64     `json:"user_id"`
	Username     string    `json:"username,omitempty"`
	FirstName    string    `json:"first_name,omitempty"`
	LastName     string    `json:"last_name,omitempty"`
	LanguageCode string    `json:"language_code,omitempty"`
	IsPremium    bool      `json:"is_premium,omitempty"`
	Source       string    `json:"source,omitempty"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
	Visits       int       `json:"visits"`
}

// TouchUser records an activity of the user on the given local day.
func (s *Store) TouchUser(ctx context.Context, u SeenUser, day string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO users (user_id, username, first_name, last_name, language_code, is_premium, source)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (user_id) DO UPDATE SET
				username = EXCLUDED.username, first_name = EXCLUDED.first_name,
				last_name = EXCLUDED.last_name, language_code = EXCLUDED.language_code,
				is_premium = EXCLUDED.is_premium, last_seen = now(),
				visits = users.visits + CASE WHEN users.last_seen < now() - interval '30 minutes' THEN 1 ELSE 0 END`,
			u.UserID, u.Username, u.FirstName, u.LastName, u.LanguageCode, u.IsPremium, u.Source)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO user_days (day, user_id) VALUES ($1::date, $2) ON CONFLICT DO NOTHING`, day, u.UserID)
		return err
	})
}

type UserPeriod struct {
	New    int `json:"new"`
	Active int `json:"active"`
}

type UserDay struct {
	Date   string `json:"date"`
	New    int    `json:"new"`
	Active int    `json:"active"`
}

type UserStats struct {
	Total  int        `json:"total"`
	Today  UserPeriod `json:"today"`
	Week   UserPeriod `json:"week"`
	Month  UserPeriod `json:"month"`
	Daily  []UserDay  `json:"daily"`
	Recent []SeenUser `json:"recent"`
}

// UserStats aggregates users by local days: today is the shop's current date
// (YYYY-MM-DD), tz the shop time zone name.
func (s *Store) UserStats(ctx context.Context, today time.Time, tz string, days int) (UserStats, error) {
	var st UserStats
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&st.Total); err != nil {
		return st, err
	}

	period := func(from time.Time) (UserPeriod, error) {
		var p UserPeriod
		err := s.pool.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM users WHERE (first_seen AT TIME ZONE $2)::date >= $1::date),
				(SELECT count(DISTINCT user_id) FROM user_days WHERE day >= $1::date)`,
			from.Format("2006-01-02"), tz).Scan(&p.New, &p.Active)
		return p, err
	}
	var err error
	if st.Today, err = period(today); err != nil {
		return st, err
	}
	if st.Week, err = period(today.AddDate(0, 0, -6)); err != nil {
		return st, err
	}
	if st.Month, err = period(today.AddDate(0, 0, -29)); err != nil {
		return st, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT to_char(d, 'YYYY-MM-DD'),
			(SELECT count(*) FROM users u WHERE (u.first_seen AT TIME ZONE $3)::date = d::date),
			(SELECT count(*) FROM user_days ud WHERE ud.day = d::date)
		FROM generate_series($1::date, $2::date, interval '1 day') AS d
		ORDER BY d`,
		today.AddDate(0, 0, -(days-1)).Format("2006-01-02"), today.Format("2006-01-02"), tz)
	if err != nil {
		return st, err
	}
	st.Daily, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (UserDay, error) {
		var d UserDay
		return d, row.Scan(&d.Date, &d.New, &d.Active)
	})
	if err != nil {
		return st, err
	}

	rows, err = s.pool.Query(ctx, `
		SELECT user_id, username, first_name, last_name, language_code, is_premium, source, first_seen, last_seen, visits
		FROM users ORDER BY first_seen DESC LIMIT 15`)
	if err != nil {
		return st, err
	}
	st.Recent, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (SeenUser, error) {
		var u SeenUser
		return u, row.Scan(&u.UserID, &u.Username, &u.FirstName, &u.LastName, &u.LanguageCode, &u.IsPremium,
			&u.Source, &u.FirstSeen, &u.LastSeen, &u.Visits)
	})
	return st, err
}
