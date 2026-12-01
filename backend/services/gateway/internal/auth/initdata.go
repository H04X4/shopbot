// Package auth validates Telegram Mini App launch data (initData).
// See https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrMissing   = errors.New("init data is missing")
	ErrSignature = errors.New("init data signature is invalid")
	ErrExpired   = errors.New("init data is expired")
	ErrNoUser    = errors.New("init data has no user")
)

// User is the Telegram user that opened the Mini App.
type User struct {
	ID              int64  `json:"id"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name,omitempty"`
	Username        string `json:"username,omitempty"`
	LanguageCode    string `json:"language_code,omitempty"`
	IsPremium       bool   `json:"is_premium,omitempty"`
	AllowsWriteToPM bool   `json:"allows_write_to_pm,omitempty"`
	PhotoURL        string `json:"photo_url,omitempty"`
}

type InitData struct {
	User       User
	AuthDate   time.Time
	QueryID    string
	StartParam string
}

// Validate checks the HMAC signature of raw init data against the bot token.
func Validate(raw, botToken string, maxAge time.Duration, now time.Time) (InitData, error) {
	if raw == "" {
		return InitData{}, ErrMissing
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return InitData{}, ErrSignature
	}
	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) == 0 {
		return InitData{}, ErrSignature
	}

	secret := hmacSHA256([]byte("WebAppData"), []byte(botToken))
	// Clients send the "signature" field (Ed25519, for third parties) as part of
	// the signed data; older clients don't have it at all. Accept both forms.
	if !hmac.Equal(hmacSHA256(secret, checkString(values, "")), hash) &&
		!hmac.Equal(hmacSHA256(secret, checkString(values, "signature")), hash) {
		return InitData{}, ErrSignature
	}

	ts, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return InitData{}, ErrSignature
	}
	data := InitData{
		AuthDate:   time.Unix(ts, 0),
		QueryID:    values.Get("query_id"),
		StartParam: values.Get("start_param"),
	}
	if maxAge > 0 && now.Sub(data.AuthDate) > maxAge {
		return InitData{}, ErrExpired
	}

	if err := json.Unmarshal([]byte(values.Get("user")), &data.User); err != nil || data.User.ID == 0 {
		return InitData{}, ErrNoUser
	}
	return data, nil
}

// checkString builds the "key=value\n..." string from all fields except hash
// (and the optional exclude key), sorted alphabetically.
func checkString(values url.Values, exclude string) []byte {
	keys := make([]string, 0, len(values))
	for k := range values {
		if k == "hash" || k == exclude {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, len(keys))
	for i, k := range keys {
		pairs[i] = k + "=" + values.Get(k)
	}
	return []byte(strings.Join(pairs, "\n"))
}

func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}
