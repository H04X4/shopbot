// Package letu reads cosmetics and perfume from letu.ru (Л'Этуаль) through
// the public JSON API of the website. Sections are ready-made searches: the
// API filters reliably by text, not by catalog section.
package letu

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"shopbot/importer/internal/htmltext"
	"shopbot/importer/internal/source"
	"shopbot/pkg/contracts"
)

// Categories are offered in the admin panel; Query is what is searched.
var Categories = []Section{
	{Category: source.Category{ID: "face", Title: "Кремы для лица", Icon: "diffuser"}, Query: "крем для лица"},
	{Category: source.Category{ID: "serum", Title: "Сыворотки", Icon: "diffuser"}, Query: "сыворотка для лица"},
	{Category: source.Category{ID: "mascara", Title: "Тушь", Icon: "box"}, Query: "тушь для ресниц"},
	{Category: source.Category{ID: "lipstick", Title: "Помады", Icon: "box"}, Query: "помада для губ"},
	{Category: source.Category{ID: "foundation", Title: "Тональные", Icon: "box"}, Query: "тональный крем"},
	{Category: source.Category{ID: "eyeshadow", Title: "Тени для век", Icon: "box"}, Query: "тени для век"},
	{Category: source.Category{ID: "perfume-women", Title: "Женские ароматы", Icon: "diffuser"}, Query: "парфюмерная вода женская"},
	{Category: source.Category{ID: "perfume-men", Title: "Мужские ароматы", Icon: "diffuser"}, Query: "туалетная вода мужская"},
	{Category: source.Category{ID: "shampoo", Title: "Шампуни", Icon: "diffuser"}, Query: "шампунь для всех типов волос"},
	{Category: source.Category{ID: "hands", Title: "Кремы для рук", Icon: "diffuser"}, Query: "крем для рук питательный"},
	{Category: source.Category{ID: "shower", Title: "Гели для душа", Icon: "diffuser"}, Query: "гель для душа увлажняющий"},
	{Category: source.Category{ID: "nails", Title: "Лаки для ногтей", Icon: "box"}, Query: "лак для ногтей"},
}

// Section is a category backed by a search query.
type Section struct {
	source.Category
	Query string
}

const name = "Л'Этуаль"

var (
	idRe     = regexp.MustCompile(`^\d{3,20}$`)
	volumeRe = regexp.MustCompile(`\d\s*(мл|л|г|шт)\.?$`)
)

type Client struct {
	base  string
	fetch *source.Fetcher
}

func New(base string) *Client {
	return &Client{
		base:  strings.TrimRight(base, "/"),
		fetch: source.NewFetcher(name, 20*time.Second, 400*time.Millisecond),
	}
}

// SetGap changes the pause between requests (tests use 0).
func (c *Client) SetGap(d time.Duration) { c.fetch.SetGap(d) }

func (c *Client) Info() source.Info {
	cats := make([]source.Category, len(Categories))
	for i, s := range Categories {
		cats[i] = s.Category
	}
	return source.Info{ID: "letu", Title: name, Subtitle: "Косметика", Available: true, Categories: cats}
}

func (c *Client) api(ctx context.Context, path string, q url.Values, out any) error {
	q.Set("pushSite", "storeMobileRU")
	data, err := c.fetch.Get(ctx, c.base+"/s/api"+path+"?"+q.Encode(), "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return source.Limited("сайт " + name + " ответил не так, как ожидалось — попробуйте позже")
	}
	return nil
}

// Search finds products by text; a section searches its own query.
func (c *Client) Search(ctx context.Context, categoryID, query string, offset, limit int) ([]source.Item, int, error) {
	if query == "" {
		for _, s := range Categories {
			if s.ID == categoryID {
				query = s.Query
			}
		}
	}
	if query == "" {
		return nil, 0, source.NotFound("раздел не найден")
	}
	var resp struct {
		Total    int `json:"totalNumRecs"`
		Products []struct {
			ID         string   `json:"repositoryId"`
			Name       string   `json:"displayName"`
			Brand      string   `json:"brandName"`
			Image      string   `json:"largeImageUrl"`
			Price      float64  `json:"discountedPrice"`
			RawPrice   float64  `json:"rawPrice"`
			Gone       bool     `json:"noLongerAvailable"`
			Categories []string `json:"analyticsCategory"`
		} `json:"products"`
	}
	q := url.Values{}
	q.Set("Ntt", query)
	q.Set("resultListPath", "/search")
	q.Set("No", strconv.Itoa(offset))
	q.Set("Nrpp", strconv.Itoa(limit))
	if err := c.api(ctx, "/product/listing/v1/products", q, &resp); err != nil {
		return nil, 0, err
	}
	items := make([]source.Item, 0, len(resp.Products))
	for _, p := range resp.Products {
		if p.Gone || !idRe.MatchString(p.ID) {
			continue
		}
		it := source.Item{
			ID: p.ID, Name: p.Name, Brand: p.Brand, Image: c.abs(p.Image),
			Price: kopecks(p.Price), OldPrice: kopecks(p.RawPrice), Category: last(p.Categories),
		}
		if it.OldPrice <= it.Price {
			it.OldPrice = 0
		}
		if it.Price > 0 {
			items = append(items, it)
		}
	}
	return items, resp.Total, nil
}

type media []struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type sku struct {
	DisplayName string `json:"displayName"`
	InStock     bool   `json:"isInStock"`
	Media       media  `json:"media"`
	Price       struct {
		Amount    float64 `json:"amount"`
		ListPrice float64 `json:"listPrice"`
	} `json:"price"`
}

// Details loads the product card; of several volumes or shades the cheapest
// one in stock is taken.
func (c *Client) Details(ctx context.Context, id string) (source.Details, error) {
	if !idRe.MatchString(id) {
		return source.Details{}, source.NotFound("товар не найден на сайте " + name)
	}
	var p struct {
		Name        string   `json:"displayName"`
		SefPath     string   `json:"sefPath"`
		Category    string   `json:"defaultCategoryName"`
		Categories  []string `json:"analyticsCategory"`
		Composition string   `json:"composition"`
		Usage       string   `json:"usageInstructions"`
		Gone        bool     `json:"isNoLongerAvailable"`
		Brand       struct {
			Name string `json:"name"`
		} `json:"brand"`
		Description struct {
			Long string `json:"longDescription"`
		} `json:"description"`
		Media media `json:"media"`
		Skus  []sku `json:"skuList"`
	}
	if err := c.api(ctx, "/product/v1/product-detail/"+id, url.Values{}, &p); err != nil {
		return source.Details{}, err
	}
	s, ok := pick(p.Skus)
	if !ok || p.Name == "" {
		return source.Details{}, source.NotFound("товар не найден на сайте " + name)
	}

	d := source.Details{
		Item: source.Item{
			ID: id, Name: p.Name, Brand: p.Brand.Name, Category: p.Category,
			Price: kopecks(s.Price.Amount), OldPrice: kopecks(s.Price.ListPrice),
		},
		Description: description(p.Description.Long, p.Usage, p.Composition),
		URL:         c.base + "/product/" + last(strings.Split(p.SefPath, "/")) + "/" + id,
	}
	if d.Category == "" {
		d.Category = last(p.Categories)
	}
	if d.OldPrice <= d.Price {
		d.OldPrice = 0
	}
	if v := strings.TrimSpace(s.DisplayName); v != "" && !strings.Contains(strings.ToLower(d.Name), strings.ToLower(v)) {
		d.Name += ", " + v
	}

	seen := map[string]bool{}
	for _, m := range append(append(media{}, s.Media...), p.Media...) {
		if u := c.abs(m.URL); m.Type == "img" && u != "" && !seen[u] {
			seen[u] = true
			d.Images = append(d.Images, u)
		}
	}
	if len(d.Images) > 0 {
		d.Image = d.Images[0]
	}

	var specs []contracts.Spec
	if d.Category != "" {
		specs = append(specs, contracts.Spec{Name: "Тип", Value: d.Category})
	}
	label := "Вариант"
	if volumeRe.MatchString(strings.TrimSpace(s.DisplayName)) {
		label = "Объём"
	}
	if v := strings.TrimSpace(s.DisplayName); v != "" {
		specs = append(specs, contracts.Spec{Name: label, Value: v})
		d.KeySpecs = append(d.KeySpecs, contracts.Spec{Name: label, Value: v})
	}
	if len(p.Skus) > 1 {
		var all []string
		for _, x := range p.Skus {
			if v := strings.TrimSpace(x.DisplayName); v != "" {
				all = append(all, v)
			}
		}
		specs = append(specs, contracts.Spec{Name: "Все варианты на сайте", Value: strings.Join(all, ", ")})
	}
	if len(specs) > 0 {
		d.Specs = []contracts.SpecGroup{{Name: "Характеристики", Items: specs}}
	}
	return d, nil
}

// Image downloads a product photo from the site.
func (c *Client) Image(ctx context.Context, u string) ([]byte, error) {
	return c.fetch.Image(ctx, u, c.base+"/common/img/")
}

// pick chooses the cheapest variant in stock, or the cheapest at all.
func pick(skus []sku) (sku, bool) {
	var best sku
	found := false
	for _, s := range skus {
		if s.Price.Amount <= 0 {
			continue
		}
		better := !found ||
			(s.InStock && !best.InStock) ||
			(s.InStock == best.InStock && s.Price.Amount < best.Price.Amount)
		if better {
			best, found = s, true
		}
	}
	return best, found
}

// description joins the text, usage and composition; store notices about
// delivery from abroad do not belong in our shop.
func description(long, usage, composition string) string {
	var paras []string
	for _, p := range strings.Split(htmltext.ToText(long), "\n") {
		if strings.HasPrefix(strings.TrimSpace(p), "Важная информация") {
			continue
		}
		paras = append(paras, p)
	}
	text := strings.TrimSpace(strings.Join(paras, "\n"))
	if u := strings.TrimSpace(htmltext.ToText(usage)); u != "" {
		text += "\n\nПрименение:\n" + u
	}
	if c := strings.TrimSpace(htmltext.ToText(composition)); c != "" {
		text += "\n\nСостав:\n" + c
	}
	return strings.TrimSpace(text)
}

func (c *Client) abs(path string) string {
	if path == "" || strings.HasPrefix(path, "http") {
		return path
	}
	return c.base + "/" + strings.TrimLeft(path, "/")
}

func kopecks(rubles float64) int64 { return int64(rubles*100 + 0.5) }

func last(list []string) string {
	for i := len(list) - 1; i >= 0; i-- {
		if v := strings.TrimSpace(list[i]); v != "" {
			return v
		}
	}
	return ""
}
