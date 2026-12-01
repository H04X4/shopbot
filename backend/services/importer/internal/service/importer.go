// Package service implements product import: browse a store, preview a
// product and copy it (with photos) into our catalog.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"shopbot/importer/internal/catalogclient"
	"shopbot/importer/internal/htmltext"
	"shopbot/importer/internal/source"
	"shopbot/pkg/contracts"
)

var (
	ErrInvalidInput  = errors.New("invalid input")
	ErrAlreadyAdded  = errors.New("этот товар уже добавлен в каталог")
	ErrUnknownSource = errors.New("такого магазина для импорта нет")
)

const (
	maxImages = 8
	pageSize  = 20
)

// Stores that close their sites to programs. We do not get around bot
// protection, so they are only listed with the reason.
var unavailable = []source.Info{
	{ID: "dns", Title: "DNS", Note: "защита от ботов Qrator"},
	{ID: "vseinstrumenti", Title: "ВсеИнструменты.ру", Note: "капча ServicePipe"},
	{ID: "goldapple", Title: "Золотое Яблоко", Note: "проверка устройства"},
	{ID: "lamoda", Title: "Lamoda", Note: "капча ServicePipe"},
}

type SearchResult struct {
	Total int          `json:"total"`
	Items []SearchItem `json:"items"`
}

type SearchItem struct {
	source.Item
	InCatalog int64 `json:"in_catalog,omitempty"` // our product id when already imported
}

type Preview struct {
	source.Details
	InCatalog int64 `json:"in_catalog,omitempty"`
}

// ImportRequest: prices are what the shop will charge (kopecks). With a zero
// price the store price is taken, changed by Markup percent (−10 is a discount).
type ImportRequest struct {
	CategoryID int64 `json:"category_id"`
	Price      int64 `json:"price"`
	OldPrice   int64 `json:"old_price"`
	Markup     int   `json:"markup"`
}

type Importer struct {
	log     *slog.Logger
	catalog *catalogclient.Client
	stores  map[string]source.Store
	order   []source.Store
}

func New(log *slog.Logger, catalog *catalogclient.Client, stores ...source.Store) *Importer {
	s := &Importer{log: log, catalog: catalog, stores: map[string]source.Store{}, order: stores}
	for _, st := range stores {
		s.stores[st.Info().ID] = st
	}
	return s
}

// Sources lists the stores to import from, then the ones that are closed.
func (s *Importer) Sources() []source.Info {
	out := make([]source.Info, 0, len(s.order)+len(unavailable))
	for _, st := range s.order {
		out = append(out, st.Info())
	}
	return append(out, unavailable...)
}

func (s *Importer) store(id string) (source.Store, error) {
	if st, ok := s.stores[id]; ok {
		return st, nil
	}
	return nil, ErrUnknownSource
}

func key(storeID, id string) string { return storeID + ":" + id }

func (s *Importer) Search(ctx context.Context, storeID, categoryID, query string, page int) (SearchResult, error) {
	st, err := s.store(storeID)
	if err != nil {
		return SearchResult{}, err
	}
	query = strings.TrimSpace(query)
	if query == "" && !knownCategory(st, categoryID) {
		return SearchResult{}, fmt.Errorf("%w: выберите раздел или введите запрос", ErrInvalidInput)
	}
	if len([]rune(query)) > 80 {
		return SearchResult{}, fmt.Errorf("%w: слишком длинный запрос", ErrInvalidInput)
	}
	if page < 0 || page > 50 {
		page = 0
	}
	items, total, err := st.Search(ctx, categoryID, query, page*pageSize, pageSize)
	if err != nil {
		return SearchResult{}, err
	}
	imported, _ := s.catalog.Imported(ctx)
	out := SearchResult{Total: total, Items: make([]SearchItem, 0, len(items))}
	for _, it := range items {
		out.Items = append(out.Items, SearchItem{Item: it, InCatalog: imported[key(storeID, it.ID)]})
	}
	return out, nil
}

func (s *Importer) Preview(ctx context.Context, storeID, id string) (Preview, error) {
	st, err := s.store(storeID)
	if err != nil {
		return Preview{}, err
	}
	d, err := st.Details(ctx, id)
	if err != nil {
		return Preview{}, err
	}
	imported, _ := s.catalog.Imported(ctx)
	return Preview{Details: d, InCatalog: imported[key(storeID, id)]}, nil
}

// Import copies a product with its photos into the catalog.
func (s *Importer) Import(ctx context.Context, storeID, id string, req ImportRequest) (contracts.Product, error) {
	st, err := s.store(storeID)
	if err != nil {
		return contracts.Product{}, err
	}
	if req.CategoryID <= 0 {
		return contracts.Product{}, fmt.Errorf("%w: выберите категорию магазина", ErrInvalidInput)
	}
	if req.Markup < -90 || req.Markup > 300 {
		return contracts.Product{}, fmt.Errorf("%w: наценка — от −90%% до +300%%", ErrInvalidInput)
	}
	imported, err := s.catalog.Imported(ctx)
	if err != nil {
		return contracts.Product{}, err
	}
	if imported[key(storeID, id)] != 0 {
		return contracts.Product{}, ErrAlreadyAdded
	}

	d, err := st.Details(ctx, id)
	if err != nil {
		return contracts.Product{}, err
	}
	images := s.copyImages(ctx, st, d.Images)

	price, oldPrice := req.Price, req.OldPrice
	if price <= 0 {
		price, oldPrice = WithMarkup(d.Price, req.Markup), WithMarkup(d.OldPrice, req.Markup)
	}
	if oldPrice <= price {
		oldPrice = 0
	}

	p := contracts.Product{
		CategoryID:  req.CategoryID,
		Name:        htmltext.Truncate(d.Name, 120),
		Subtitle:    subtitle(d.KeySpecs),
		Description: htmltext.Truncate(d.Description, 5000),
		Price:       price,
		OldPrice:    oldPrice,
		Icon:        iconFor(st, d.Category),
		Images:      images,
		Gradient:    []string{"#F5F5F7", "#ECECEF"},
		InStock:     true,
		IsActive:    true,
		Brand:       d.Brand,
		Specs:       d.Specs,
		Source:      key(storeID, id),
	}
	created, err := s.catalog.Create(ctx, p)
	if err != nil {
		return contracts.Product{}, err
	}
	s.log.Info("product imported", "source", p.Source, "product_id", created.ID, "photos", len(images))
	return created, nil
}

// WithMarkup changes a price (kopecks) by percent and rounds it to rubles.
func WithMarkup(kopecks int64, percent int) int64 {
	if kopecks <= 0 {
		return 0
	}
	return (kopecks*int64(100+percent) + 5000) / 10000 * 100
}

// copyImages downloads store photos in parallel and re-hosts them in our
// catalog, so the shop never depends on the store's CDN.
func (s *Importer) copyImages(ctx context.Context, st source.Store, urls []string) []string {
	if len(urls) > maxImages {
		urls = urls[:maxImages]
	}
	out := make([]string, len(urls))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)
	for i, u := range urls {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			data, err := st.Image(ctx, u)
			if err != nil {
				s.log.Warn("download photo", "url", u, "err", err)
				return
			}
			url, err := s.catalog.Upload(ctx, data)
			if err != nil {
				s.log.Warn("upload photo", "err", err)
				return
			}
			out[i] = url
		})
	}
	wg.Wait()
	kept := out[:0]
	for _, u := range out {
		if u != "" {
			kept = append(kept, u)
		}
	}
	return kept
}

// subtitle is a short line from the key characteristics.
func subtitle(keys []contracts.Spec) string {
	var parts []string
	for _, k := range keys {
		if len(parts) == 2 {
			break
		}
		v := strings.TrimSpace(k.Value)
		if v == "" || strings.EqualFold(v, "да") || strings.EqualFold(v, "нет") {
			continue
		}
		parts = append(parts, v)
	}
	return htmltext.Truncate(strings.Join(parts, " · "), 120)
}

func iconFor(st source.Store, category string) string {
	for _, c := range st.Info().Categories {
		if strings.EqualFold(c.Title, category) {
			return c.Icon
		}
	}
	return "box"
}

func knownCategory(st source.Store, id string) bool {
	for _, c := range st.Info().Categories {
		if c.ID == id {
			return true
		}
	}
	return false
}
