// Package devon reads power tools from devonrussia.ru (DEVON, LEIYA, D.BOR).
// The site renders pages on the server: lists and product cards come from
// their schema.org markup, characteristics from the page data.
package devon

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"shopbot/importer/internal/source"
	"shopbot/pkg/contracts"
)

// Categories are sections of the site's catalog (their URL names).
var Categories = []source.Category{
	{ID: "akkumulyatornye-instrumenty", Title: "Аккумуляторные", Icon: "charger"},
	{ID: "setevye-instrumenty", Title: "Сетевые", Icon: "cable"},
	{ID: "dreli-shurupovyorty", Title: "Шуруповёрты", Icon: "devices"},
	{ID: "uglovye-shlifmashiny-bolgarki", Title: "Болгарки", Icon: "devices"},
	{ID: "perforatory", Title: "Перфораторы", Icon: "devices"},
	{ID: "gajkovyorty", Title: "Гайковёрты", Icon: "devices"},
	{ID: "cirkulyarnye-pily", Title: "Пилы", Icon: "devices"},
	{ID: "benzoinstrument", Title: "Бензоинструмент", Icon: "devices"},
	{ID: "sadovaya-tehnika", Title: "Садовая техника", Icon: "home"},
	{ID: "kompressory", Title: "Компрессоры", Icon: "devices"},
	{ID: "ruchnoj-instrument", Title: "Ручной инструмент", Icon: "box"},
	{ID: "akkumulyatory-i-zaryadnye-ustrojstva", Title: "Аккумуляторы и ЗУ", Icon: "charger"},
	{ID: "osnastka", Title: "Оснастка", Icon: "box"},
}

const (
	name       = "DEVON"
	pageSize   = 20 // the site shows 20 products per page
	imageHost  = "https://avatars.mds.yandex.net/get-yastore/"
	thumbSize  = "x480"
	importSize = "x1280"
)

var (
	idRe       = regexp.MustCompile(`^[a-z0-9-]{3,200}$`)
	ldRe       = regexp.MustCompile(`(?s)<script[^>]*application/ld\+json[^>]*>(.*?)</script>`)
	pageLinkRe = regexp.MustCompile(`[?&]page=(\d+)`)
	oldPriceRe = regexp.MustCompile(`data-testid="price"[^>]*>([^<]+)<`)
	groupRe    = regexp.MustCompile(`\{"id":"([0-9a-f-]{36})","isDefault":(?:true|false),"priority":\d+,"title":"((?:[^"\\]|\\.)*)"`)
	specRe     = regexp.MustCompile(`\{"id":"[0-9a-f-]{36}","slug":"[^"]*","title":"((?:[^"\\]|\\.)*)","value":"((?:[^"\\]|\\.)*)","values":\[[^\]]*\],"isGrouping":(?:true|false),"displaySequence":(\d+),"groupId":"([0-9a-f-]{36})","groupDisplaySequence":(\d+)`)
)

// Service fields of the site that mean nothing to a customer.
var hiddenSpecs = map[string]bool{
	"Объединить в похожие товары":              true,
	"Название модели для шаблона наименования": true,
	"Цена со скидкой, руб":                     true,
	"Количество заводских упаковок":            true,
	"Партномер":              true,
	"Класс опасности товара": true,
	"Бренд":                  true, // shown separately
}

// Characteristics that make a good one-line summary, in order of preference.
var keySpecs = []string{
	"Мощность, Вт", "Напряжение аккумулятора", "Крутящий момент, Нм", "Емкость, А•ч",
	"Диаметр диска, мм", "Энергия удара, Дж", "Тип питания", "Тип двигателя",
}

type Client struct {
	base  string
	fetch *source.Fetcher
}

// New creates a client; the site answers slowly at times, so the timeout is generous.
func New(base string) *Client {
	return &Client{
		base:  strings.TrimRight(base, "/"),
		fetch: source.NewFetcher(name, 25*time.Second, time.Second),
	}
}

// SetGap changes the pause between requests (tests use 0).
func (c *Client) SetGap(d time.Duration) { c.fetch.SetGap(d) }

func (c *Client) Info() source.Info {
	return source.Info{ID: "devon", Title: "DEVON", Subtitle: "Инструменты", Available: true, Categories: Categories}
}

func (c *Client) page(ctx context.Context, path string) (string, error) {
	data, err := c.fetch.Get(ctx, c.base+path, "text/html")
	return string(data), err
}

// Search lists a catalog section or the site search; the site pages by 20.
func (c *Client) Search(ctx context.Context, categoryID, query string, offset, _ int) ([]source.Item, int, error) {
	q := url.Values{}
	page := offset/pageSize + 1
	if page > 1 {
		q.Set("page", strconv.Itoa(page))
	}
	path := "/catalog/" + url.PathEscape(categoryID)
	if query != "" {
		q.Set("query", query)
		path = "/search"
	} else if !idRe.MatchString(categoryID) {
		return nil, 0, fmt.Errorf("unknown section")
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	h, err := c.page(ctx, path)
	if err != nil {
		return nil, 0, err
	}

	// OfferCatalog has names, photos and prices; ItemList has links, in the same order.
	var offers struct {
		Items []struct {
			Name  string `json:"name"`
			Image string `json:"image"`
			Price string `json:"price"`
		} `json:"itemListElement"`
	}
	var links struct {
		Items []struct {
			URL  string `json:"url"`
			Name string `json:"name"`
		} `json:"itemListElement"`
	}
	for _, raw := range ldBlocks(h) {
		switch ldType(raw) {
		case "OfferCatalog":
			_ = json.Unmarshal(raw, &offers)
		case "ItemList":
			_ = json.Unmarshal(raw, &links)
		}
	}
	byName := map[string]int{}
	for i, o := range offers.Items {
		byName[o.Name] = i
	}
	items := make([]source.Item, 0, len(links.Items))
	for i, l := range links.Items {
		id := strings.TrimPrefix(l.URL, "/products/")
		if id == l.URL || !idRe.MatchString(id) {
			continue
		}
		j, ok := byName[l.Name]
		if !ok && i < len(offers.Items) {
			j, ok = i, true
		}
		if !ok {
			continue
		}
		o := offers.Items[j]
		it := source.Item{ID: id, Name: html.UnescapeString(l.Name), Image: resize(o.Image, thumbSize), Price: source.Rubles(o.Price)}
		if it.Price > 0 {
			items = append(items, it)
		}
	}

	// The site shows no total, only page links: estimate it from the last one.
	total := offset + len(items)
	for _, m := range pageLinkRe.FindAllStringSubmatch(h, -1) {
		if n, _ := strconv.Atoi(m[1]); n*pageSize > total {
			total = n * pageSize
		}
	}
	return items, total, nil
}

// Details reads a product page: schema.org card plus characteristics.
func (c *Client) Details(ctx context.Context, id string) (source.Details, error) {
	if !idRe.MatchString(id) {
		return source.Details{}, source.NotFound("товар не найден на сайте DEVON")
	}
	h, err := c.page(ctx, "/products/"+id)
	if err != nil {
		return source.Details{}, err
	}
	var p struct {
		Name        string          `json:"name"`
		Image       json.RawMessage `json:"image"`
		Description string          `json:"description"`
		Category    string          `json:"category"`
		Brand       struct {
			Name string `json:"name"`
		} `json:"brand"`
		Offers struct {
			Price json.RawMessage `json:"price"`
		} `json:"offers"`
	}
	found := false
	for _, raw := range ldBlocks(h) {
		if ldType(raw) == "Product" {
			found = json.Unmarshal(raw, &p) == nil
			break
		}
	}
	if !found || p.Name == "" {
		return source.Details{}, source.NotFound("товар не найден на сайте DEVON")
	}

	d := source.Details{
		Item: source.Item{
			ID: id, Name: html.UnescapeString(p.Name), Brand: p.Brand.Name,
			Price: source.Rubles(strings.Trim(string(p.Offers.Price), `"`)),
		},
		Description: strings.TrimSpace(html.UnescapeString(p.Description)),
		URL:         c.base + "/products/" + id,
	}
	if i := strings.LastIndex(p.Category, "/"); i >= 0 {
		d.Category = p.Category[i+1:]
	} else {
		d.Category = p.Category
	}
	if m := oldPriceRe.FindStringSubmatch(h); m != nil {
		if old := source.Rubles(m[1]); old > d.Price {
			d.OldPrice = old
		}
	}
	for _, img := range images(p.Image) {
		d.Images = append(d.Images, resize(img, importSize))
	}
	if len(d.Images) > 0 {
		d.Image = resize(d.Images[0], thumbSize)
	}
	d.Specs, d.KeySpecs = specs(h)
	return d, nil
}

// Image downloads a product photo from the site's image CDN.
func (c *Client) Image(ctx context.Context, u string) ([]byte, error) {
	return c.fetch.Image(ctx, u, imageHost)
}

func ldBlocks(h string) []json.RawMessage {
	var out []json.RawMessage
	for _, m := range ldRe.FindAllStringSubmatch(h, -1) {
		if json.Valid([]byte(m[1])) {
			out = append(out, json.RawMessage(m[1]))
		}
	}
	return out
}

func ldType(raw json.RawMessage) string {
	var v struct {
		Type string `json:"@type"`
	}
	_ = json.Unmarshal(raw, &v)
	return v.Type
}

// images accepts both "url" and ["url", ...].
func images(raw json.RawMessage) []string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var one string
	if json.Unmarshal(raw, &one) == nil && one != "" {
		return []string{one}
	}
	return nil
}

// resize picks a size of a Yandex image ("…/orig" → "…/x1280").
func resize(u, size string) string {
	if !strings.HasPrefix(u, imageHost) {
		return u
	}
	if i := strings.LastIndex(u, "/"); i > len(imageHost) {
		return u[:i+1] + size
	}
	return u
}

type spec struct {
	title, value, group string
	seq                 int
}

// specs collects characteristics from the page data, grouped as on the site.
func specs(h string) ([]contracts.SpecGroup, []contracts.Spec) {
	groupTitle := map[string]string{}
	for _, m := range groupRe.FindAllStringSubmatch(h, -1) {
		groupTitle[m[1]] = unquote(m[2])
	}
	seen := map[string]bool{}
	var list []spec
	for _, m := range specRe.FindAllStringSubmatch(h, -1) {
		title, value := unquote(m[1]), cleanValue(unquote(m[2]))
		if title == "" || value == "" || seen[title] || hiddenSpecs[title] {
			continue
		}
		seen[title] = true
		seq, _ := strconv.Atoi(m[3])
		list = append(list, spec{title: title, value: value, group: m[4], seq: seq})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].seq < list[j].seq })

	var groups []contracts.SpecGroup
	index := map[string]int{}
	for _, s := range list {
		i, ok := index[s.group]
		if !ok {
			name := groupTitle[s.group]
			if name == "" {
				name = "Характеристики"
			}
			i = len(groups)
			index[s.group] = i
			groups = append(groups, contracts.SpecGroup{Name: name})
		}
		groups[i].Items = append(groups[i].Items, contracts.Spec{Name: s.title, Value: s.value})
	}

	var keys []contracts.Spec
	for _, want := range keySpecs {
		for _, s := range list {
			if s.title == want {
				keys = append(keys, contracts.Spec{Name: s.title, Value: withUnit(s.title, s.value)})
			}
		}
	}
	return groups, keys
}

// withUnit moves the unit from a title like "Крутящий момент, Нм" to the value.
func withUnit(title, value string) string {
	if i := strings.LastIndex(title, ", "); i > 0 {
		if unit := title[i+2:]; len([]rune(unit)) <= 6 && !strings.HasSuffix(value, unit) {
			return value + " " + unit
		}
	}
	return value
}

// cleanValue turns "{Подсветка,Реверс}" into "Подсветка, Реверс" and a
// multi-line list into one line.
func cleanValue(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
		parts := strings.Split(v[1:len(v)-1], ",")
		for i, p := range parts {
			parts[i] = strings.TrimSpace(strings.Trim(p, `"`))
		}
		v = strings.Join(parts, ", ")
	}
	if strings.Contains(v, "\n") {
		var lines []string
		for _, l := range strings.Split(v, "\n") {
			if l = strings.TrimRight(strings.TrimSpace(l), ".;"); l != "" {
				lines = append(lines, l)
			}
		}
		v = strings.Join(lines, "; ")
	}
	return v
}

func unquote(s string) string {
	var out string
	if err := json.Unmarshal([]byte(`"`+s+`"`), &out); err != nil {
		return s
	}
	return strings.TrimSpace(out)
}
