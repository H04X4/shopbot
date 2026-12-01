// Package mvideo reads products from the M.Video storefront API (the same
// public JSON the website uses). It is polite on purpose: requests are spaced
// out and cached, and when the store limits us we stop and report it instead
// of trying to get around the protection.
package mvideo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"shopbot/importer/internal/htmltext"
	"shopbot/importer/internal/source"
	"shopbot/pkg/contracts"
)

// ErrLimited means the store temporarily refused to answer.
var ErrLimited = source.Limited("М.Видео временно ограничило запросы — попробуйте через минуту")

// ErrNotFound means the product does not exist (anymore).
var ErrNotFound = source.NotFound("товар не найден на М.Видео")

type (
	Category = source.Category
	Item     = source.Item
	Details  = source.Details
)

// Categories were checked against the storefront.
var Categories = []Category{
	{ID: "3967", Title: "Наушники", Icon: "headphones"},
	{ID: "205", Title: "Смартфоны", Icon: "devices"},
	{ID: "400", Title: "Смарт-часы", Icon: "watch"},
	{ID: "930", Title: "Планшеты", Icon: "devices"},
	{ID: "118", Title: "Ноутбуки", Icon: "devices"},
	{ID: "1682", Title: "Телевизоры", Icon: "projector"},
	{ID: "2291", Title: "Экшн-камеры", Icon: "camera"},
	{ID: "2457", Title: "Роботы-пылесосы", Icon: "home"},
	{ID: "569", Title: "Кофемашины", Icon: "coffee"},
	{ID: "470", Title: "Фены", Icon: "home"},
}

type Client struct {
	http      *http.Client
	base      string
	imageBase string
	cookies   string

	mu      sync.Mutex // serializes requests to space them out
	last    time.Time
	gap     time.Duration
	cacheMu sync.Mutex
	cache   map[string]cached
}

type cached struct {
	at   time.Time
	data []byte
}

const (
	userAgent = source.UserAgent
	cacheTTL  = 10 * time.Minute
)

func New(base, imageBase, cookies string) *Client {
	return &Client{
		http:      &http.Client{Timeout: 20 * time.Second},
		base:      strings.TrimRight(base, "/"),
		imageBase: strings.TrimRight(imageBase, "/"),
		cookies:   cookies,
		gap:       400 * time.Millisecond,
		cache:     map[string]cached{},
	}
}

// Info describes M.Video in the admin panel.
func (c *Client) Info() source.Info {
	return source.Info{ID: "mvideo", Title: "М.Видео", Subtitle: "Техника", Available: true, Categories: Categories}
}

// do sends one request (spaced out from the previous one) and caches GETs.
func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	key := method + " " + path
	if body != nil {
		b, _ := json.Marshal(body)
		key += " " + string(b)
	}
	if data, ok := c.fromCache(key); ok {
		return json.Unmarshal(data, out)
	}

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "ru-RU,ru")
	req.Header.Set("Referer", c.base+"/")
	req.Header.Set("Cookie", c.cookies)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	c.wait()
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("М.Видео не отвечает: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}

	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode == 429 || resp.StatusCode == 401 || resp.StatusCode == 403,
		resp.StatusCode == 400 && bytes.Contains(data, []byte("cookie(s) should be passed")):
		return ErrLimited
	default:
		return fmt.Errorf("М.Видео ответило %d", resp.StatusCode)
	}

	var envelope struct {
		Success *bool           `json:"success"`
		Body    json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil || len(envelope.Body) == 0 || string(envelope.Body) == "null" {
		return ErrNotFound
	}
	c.toCache(key, envelope.Body)
	return json.Unmarshal(envelope.Body, out)
}

func (c *Client) wait() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if d := c.gap - time.Since(c.last); d > 0 {
		time.Sleep(d)
	}
	c.last = time.Now()
}

func (c *Client) fromCache(key string) ([]byte, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	e, ok := c.cache[key]
	if !ok || time.Since(e.at) > cacheTTL {
		return nil, false
	}
	return e.data, true
}

func (c *Client) toCache(key string, data []byte) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if len(c.cache) > 500 {
		for k, e := range c.cache {
			if time.Since(e.at) > cacheTTL {
				delete(c.cache, k)
			}
		}
	}
	c.cache[key] = cached{at: time.Now(), data: data}
}

// ImageURL turns a storefront image path into an absolute URL.
func (c *Client) ImageURL(path string) string {
	if path == "" || strings.HasPrefix(path, "http") {
		return path
	}
	return c.imageBase + "/" + strings.TrimLeft(path, "/")
}

// Search lists products of a category, or of the whole store when query is set.
func (c *Client) Search(ctx context.Context, categoryID, query string, offset, limit int) ([]Item, int, error) {
	q := url.Values{}
	q.Set("offset", strconv.Itoa(offset))
	q.Set("limit", strconv.Itoa(limit))
	if query != "" {
		q.Set("query", query)
	} else {
		q.Set("categoryIds", categoryID)
		q.Set("doTranslit", "true")
	}
	var found struct {
		Total    int      `json:"total"`
		Products []string `json:"products"`
	}
	if err := c.do(ctx, http.MethodGet, "/bff/products/v2/search?"+q.Encode(), nil, &found); err != nil {
		return nil, 0, err
	}
	if len(found.Products) == 0 {
		return []Item{}, found.Total, nil
	}

	var list struct {
		Products []struct {
			ProductID string   `json:"productId"`
			Name      string   `json:"name"`
			BrandName string   `json:"brandName"`
			Image     string   `json:"image"`
			Images    []string `json:"images"`
			Category  struct {
				Name string `json:"name"`
			} `json:"category"`
		} `json:"products"`
	}
	err := c.do(ctx, http.MethodPost, "/bff/product-details/list", map[string]any{
		"productIds": found.Products, "mediaTypes": []string{"images"}, "category": true, "status": true,
		"brand": true, "propertyTypes": []string{"KEY"}, "propertiesConfig": map[string]int{"propertiesPortionSize": 3},
		"multioffer": false,
	}, &list)
	if err != nil {
		return nil, 0, err
	}
	prices, err := c.prices(ctx, found.Products)
	if err != nil {
		return nil, 0, err
	}

	byID := map[string]Item{}
	for _, p := range list.Products {
		img := p.Image
		if img == "" && len(p.Images) > 0 {
			img = p.Images[0]
		}
		it := Item{ID: p.ProductID, Name: p.Name, Brand: p.BrandName, Image: c.ImageURL(img), Category: p.Category.Name}
		it.Price, it.OldPrice = prices[p.ProductID][0], prices[p.ProductID][1]
		byID[p.ProductID] = it
	}
	items := make([]Item, 0, len(found.Products))
	for _, id := range found.Products { // keep the store's ranking
		if it, ok := byID[id]; ok && it.Price > 0 {
			items = append(items, it)
		}
	}
	return items, found.Total, nil
}

// prices returns [price, oldPrice] in kopecks for each product.
func (c *Client) prices(ctx context.Context, ids []string) (map[string][2]int64, error) {
	q := url.Values{}
	q.Set("productIds", strings.Join(ids, ","))
	q.Set("addBonusRubles", "true")
	q.Set("isPromoApplied", "true")
	var resp struct {
		MaterialPrices []struct {
			Price struct {
				ProductID string  `json:"productId"`
				BasePrice float64 `json:"basePrice"`
				SalePrice float64 `json:"salePrice"`
			} `json:"price"`
		} `json:"materialPrices"`
	}
	if err := c.do(ctx, http.MethodGet, "/bff/products/prices?"+q.Encode(), nil, &resp); err != nil {
		return nil, err
	}
	out := map[string][2]int64{}
	for _, m := range resp.MaterialPrices {
		sale := int64(m.Price.SalePrice * 100)
		base := int64(m.Price.BasePrice * 100)
		if sale == 0 {
			sale = base
		}
		if base <= sale {
			base = 0
		}
		out[m.Price.ProductID] = [2]int64{sale, base}
	}
	return out, nil
}

// Details loads a full product card: photos, description and characteristics.
func (c *Client) Details(ctx context.Context, id string) (Details, error) {
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		return Details{}, ErrNotFound
	}
	var p struct {
		ProductID    string   `json:"productId"`
		Name         string   `json:"name"`
		NameTranslit string   `json:"nameTranslit"`
		BrandName    string   `json:"brandName"`
		Description  string   `json:"description"`
		Image        string   `json:"image"`
		Images       []string `json:"images"`
		Category     struct {
			Name string `json:"name"`
		} `json:"category"`
		Properties struct {
			Key []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"key"`
			All []struct {
				Name       string `json:"name"`
				Properties []struct {
					Name    string `json:"name"`
					Value   string `json:"value"`
					Measure string `json:"measure"`
				} `json:"properties"`
			} `json:"all"`
		} `json:"properties"`
	}
	if err := c.do(ctx, http.MethodGet, "/bff/product-details?productId="+id, nil, &p); err != nil {
		return Details{}, err
	}
	prices, err := c.prices(ctx, []string{id})
	if err != nil {
		return Details{}, err
	}

	d := Details{
		Item: Item{
			ID: id, Name: p.Name, Brand: p.BrandName, Category: p.Category.Name,
			Price: prices[id][0], OldPrice: prices[id][1],
		},
		Description: htmltext.ToText(p.Description),
		URL:         fmt.Sprintf("%s/products/%s-%s", c.base, p.NameTranslit, id),
	}
	images := p.Images
	if len(images) == 0 && p.Image != "" {
		images = []string{p.Image}
	}
	for _, img := range images {
		d.Images = append(d.Images, c.ImageURL(img))
	}
	if len(d.Images) > 0 {
		d.Image = d.Images[0]
	}
	for _, k := range p.Properties.Key {
		if k.Name != "" && k.Value != "" {
			d.KeySpecs = append(d.KeySpecs, contracts.Spec{Name: k.Name, Value: k.Value})
		}
	}
	for _, g := range p.Properties.All {
		group := contracts.SpecGroup{Name: g.Name}
		for _, pr := range g.Properties {
			value := strings.TrimSpace(pr.Value)
			if pr.Measure != "" && !strings.HasSuffix(value, pr.Measure) {
				value += " " + pr.Measure
			}
			if pr.Name != "" && value != "" {
				group.Items = append(group.Items, contracts.Spec{Name: pr.Name, Value: value})
			}
		}
		if len(group.Items) > 0 {
			d.Specs = append(d.Specs, group)
		}
	}
	return d, nil
}

// Image downloads a product photo.
func (c *Client) Image(ctx context.Context, imageURL string) ([]byte, error) {
	if !strings.HasPrefix(imageURL, c.imageBase+"/") {
		return nil, fmt.Errorf("unexpected image host")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", c.base+"/")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
