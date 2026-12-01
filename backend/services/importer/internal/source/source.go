// Package source holds what every store we import from has in common: the
// product shapes, errors shown to the admin and a polite HTTP fetcher.
package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"shopbot/pkg/contracts"
)

// Store is a shop we can browse and copy products from.
type Store interface {
	Info() Info
	// Search lists products of a section, or of the whole store when query is set.
	Search(ctx context.Context, categoryID, query string, offset, limit int) ([]Item, int, error)
	Details(ctx context.Context, id string) (Details, error)
	Image(ctx context.Context, url string) ([]byte, error)
}

// Info describes a store in the admin panel.
type Info struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Subtitle   string     `json:"subtitle,omitempty"` // what it sells: «Техника», «Инструменты»…
	Available  bool       `json:"available"`
	Note       string     `json:"note,omitempty"`
	Categories []Category `json:"categories,omitempty"`
}

// Category is a storefront section offered in the admin panel.
type Category struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
}

// Item is a product in a search result.
type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Brand    string `json:"brand,omitempty"`
	Image    string `json:"image,omitempty"`
	Price    int64  `json:"price"`     // kopecks
	OldPrice int64  `json:"old_price"` // kopecks, 0 when no discount
	Category string `json:"category,omitempty"`
}

// Details is everything needed to create a product card.
type Details struct {
	Item
	Description string                `json:"description"`
	Images      []string              `json:"images"`
	Specs       []contracts.SpecGroup `json:"specs"`
	KeySpecs    []contracts.Spec      `json:"key_specs"`
	URL         string                `json:"url"`
}

// ErrLimited matches every "the store refused to answer" error,
// ErrNotFound every "no such product" one and ErrDown "the site did not answer".
var (
	ErrLimited  = errors.New("сайт магазина временно ограничил запросы")
	ErrNotFound = errors.New("товар не найден")
	ErrDown     = errors.New("сайт магазина не отвечает")
)

// storeError carries a message for the admin and matches a sentinel above.
type storeError struct {
	msg  string
	kind error
}

func (e storeError) Error() string        { return e.msg }
func (e storeError) Is(target error) bool { return target == e.kind }

// Limited returns an error matching ErrLimited with the store's own wording.
func Limited(msg string) error { return storeError{msg: msg, kind: ErrLimited} }

// NotFound returns an error matching ErrNotFound with the store's own wording.
func NotFound(msg string) error { return storeError{msg: msg, kind: ErrNotFound} }

// Down returns an error matching ErrDown with the store's own wording.
func Down(msg string) error { return storeError{msg: msg, kind: ErrDown} }

// UserAgent is sent with every request: we look like a regular browser
// visit, but never try to get past a captcha or bot protection.
const UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

const cacheTTL = 10 * time.Minute

// Fetcher makes polite GET requests to one store: one at a time with a
// pause between them, answers cached for a while. When the store refuses,
// it reports ErrLimited instead of retrying.
type Fetcher struct {
	name string // in errors: "DEVON"
	http *http.Client
	gap  time.Duration

	mu   sync.Mutex
	last time.Time

	cacheMu sync.Mutex
	cache   map[string]cached
}

type cached struct {
	at   time.Time
	data []byte
}

func NewFetcher(name string, timeout, gap time.Duration) *Fetcher {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSHandshakeTimeout = timeout // some stores are slow to even start talking
	return &Fetcher{name: name, http: &http.Client{Timeout: timeout, Transport: tr}, gap: gap, cache: map[string]cached{}}
}

// SetGap changes the pause between requests (tests use 0).
func (f *Fetcher) SetGap(d time.Duration) { f.gap = d }

// Get returns the body of a page or API answer; accept is the Accept header.
func (f *Fetcher) Get(ctx context.Context, url, accept string) ([]byte, error) {
	if data, ok := f.fromCache(url); ok {
		return data, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "ru-RU,ru")

	f.wait()
	resp, err := f.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, Down("сайт " + f.name + " не ответил вовремя — попробуйте ещё раз")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusGone:
		return nil, NotFound("товар не найден на сайте " + f.name)
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return nil, Limited("сайт " + f.name + " временно ограничил запросы — попробуйте через минуту")
	default:
		return nil, fmt.Errorf("сайт %s ответил %d", f.name, resp.StatusCode)
	}
	f.toCache(url, data)
	return data, nil
}

// Image downloads a product photo from one of the allowed hosts.
func (f *Fetcher) Image(ctx context.Context, url string, allowed ...string) ([]byte, error) {
	ok := false
	for _, prefix := range allowed {
		ok = ok || strings.HasPrefix(url, prefix)
	}
	if !ok {
		return nil, fmt.Errorf("unexpected image host")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := f.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

func (f *Fetcher) wait() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d := f.gap - time.Since(f.last); d > 0 {
		time.Sleep(d)
	}
	f.last = time.Now()
}

func (f *Fetcher) fromCache(key string) ([]byte, bool) {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	e, ok := f.cache[key]
	if !ok || time.Since(e.at) > cacheTTL {
		return nil, false
	}
	return e.data, true
}

func (f *Fetcher) toCache(key string, data []byte) {
	f.cacheMu.Lock()
	defer f.cacheMu.Unlock()
	if len(f.cache) > 300 {
		for k, e := range f.cache {
			if time.Since(e.at) > cacheTTL {
				delete(f.cache, k)
			}
		}
	}
	f.cache[key] = cached{at: time.Now(), data: data}
}

// Rubles converts a price like "27887", "27 887 ₽" or 1140.5 (rubles) to kopecks.
func Rubles(s string) int64 {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == ',':
			b.WriteRune('.')
		}
	}
	v, err := strconv.ParseFloat(strings.Trim(b.String(), "."), 64)
	if err != nil || v < 0 {
		return 0
	}
	return int64(v*100 + 0.5)
}
