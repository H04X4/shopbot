// Package domain describes the catalog entities and their invariants.
// Entities are the shared contracts: the catalog service owns them.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"shopbot/pkg/contracts"
)

type (
	Category  = contracts.Category
	Product   = contracts.Product
	SpecGroup = contracts.SpecGroup
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrConflict     = errors.New("conflict")
)

// ProductFilter narrows the product list. Zero values mean "no filter".
type ProductFilter struct {
	CategorySlug string
	Query        string
	IDs          []int64
	// IncludeHidden also returns products hidden from the shop (admin panel).
	IncludeHidden bool
}

const (
	MaxQueryLen    = 64
	MaxIDs         = 100
	MaxPrice       = 100_000_000_00 // 100 million rubles in kopecks
	MaxImages      = 12
	MaxDescription = 5000
)

var (
	colorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	iconRe  = regexp.MustCompile(`^[a-z0-9_-]{0,32}$`)
	mediaRe = regexp.MustCompile(`^/media/[a-f0-9]{32}\.(jpg|png|webp)$`)
	srcRe   = regexp.MustCompile(`^([a-z]+:[A-Za-z0-9_-]{1,200})?$`)
	slugRe  = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

func invalid(msg string) error { return fmt.Errorf("%w: %s", ErrInvalidInput, msg) }

func runeLen(s string) int { return utf8.RuneCountInString(s) }

// NormalizeProduct trims fields and checks business rules before saving.
func NormalizeProduct(p *Product) error {
	p.Name = strings.TrimSpace(p.Name)
	p.Subtitle = strings.TrimSpace(p.Subtitle)
	p.Description = strings.TrimSpace(p.Description)
	p.Badge = strings.TrimSpace(p.Badge)
	p.ImageURL = strings.TrimSpace(p.ImageURL)
	p.Icon = strings.TrimSpace(p.Icon)
	p.Brand = strings.TrimSpace(p.Brand)
	p.Source = strings.TrimSpace(p.Source)

	switch {
	case p.CategoryID <= 0:
		return invalid("выберите категорию")
	case p.Name == "" || runeLen(p.Name) > 120:
		return invalid("название: от 1 до 120 символов")
	case runeLen(p.Subtitle) > 120:
		return invalid("подзаголовок: до 120 символов")
	case runeLen(p.Description) > MaxDescription:
		return invalid("описание: до 5000 символов")
	case runeLen(p.Brand) > 60:
		return invalid("бренд: до 60 символов")
	case !srcRe.MatchString(p.Source):
		return invalid("некорректный источник товара")
	case p.Price <= 0 || p.Price > MaxPrice:
		return invalid("укажите цену больше нуля")
	case p.OldPrice < 0 || p.OldPrice > MaxPrice:
		return invalid("некорректная старая цена")
	case p.OldPrice != 0 && p.OldPrice <= p.Price:
		return invalid("старая цена должна быть больше текущей")
	case runeLen(p.Badge) > 16:
		return invalid("бейдж: до 16 символов")
	case !iconRe.MatchString(p.Icon):
		return invalid("некорректная иконка")
	}
	if err := normalizeImages(p); err != nil {
		return err
	}
	if err := normalizeSpecs(p); err != nil {
		return err
	}
	if len(p.Gradient) != 0 && len(p.Gradient) != 2 {
		return invalid("цвет карточки: нужно два цвета")
	}
	for _, c := range p.Gradient {
		if !colorRe.MatchString(c) {
			return invalid("цвет карточки в формате #RRGGBB")
		}
	}
	if p.Gradient == nil {
		p.Gradient = []string{}
	}
	return nil
}

// normalizeImages validates the gallery and keeps ImageURL equal to the main photo.
func normalizeImages(p *Product) error {
	if len(p.Images) == 0 && p.ImageURL != "" {
		p.Images = []string{p.ImageURL}
	}
	if len(p.Images) > MaxImages {
		return invalid(fmt.Sprintf("не больше %d фото", MaxImages))
	}
	out := make([]string, 0, len(p.Images))
	for _, img := range p.Images {
		img = strings.TrimSpace(img)
		if img == "" {
			continue
		}
		if !mediaRe.MatchString(img) {
			u, err := url.Parse(img)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(img) > 1000 {
				return invalid("ссылка на фото должна начинаться с https://")
			}
		}
		out = append(out, img)
	}
	p.Images = out
	p.ImageURL = ""
	if len(out) > 0 {
		p.ImageURL = out[0]
	}
	return nil
}

func normalizeSpecs(p *Product) error {
	if len(p.Specs) > 40 {
		return invalid("слишком много групп характеристик")
	}
	total := 0
	groups := make([]SpecGroup, 0, len(p.Specs))
	for _, g := range p.Specs {
		g.Name = strings.TrimSpace(g.Name)
		items := g.Items[:0]
		for _, it := range g.Items {
			it.Name, it.Value = strings.TrimSpace(it.Name), strings.TrimSpace(it.Value)
			if it.Name == "" || it.Value == "" {
				continue
			}
			if runeLen(it.Name) > 120 || runeLen(it.Value) > 500 {
				return invalid("слишком длинная характеристика")
			}
			items = append(items, it)
		}
		total += len(items)
		if len(items) > 0 {
			g.Items = items
			groups = append(groups, g)
		}
	}
	if total > 300 {
		return invalid("слишком много характеристик")
	}
	p.Specs = groups
	return nil
}

// NormalizeCategory trims fields, derives a slug from the title and checks rules.
func NormalizeCategory(c *Category) error {
	c.Title = strings.TrimSpace(c.Title)
	c.Icon = strings.TrimSpace(c.Icon)
	c.Slug = strings.ToLower(strings.TrimSpace(c.Slug))
	if c.Slug == "" {
		c.Slug = Slugify(c.Title)
	}
	switch {
	case c.Title == "" || runeLen(c.Title) > 40:
		return invalid("название категории: от 1 до 40 символов")
	case !slugRe.MatchString(c.Slug):
		return invalid("адрес категории: латиница, цифры и дефис")
	case !iconRe.MatchString(c.Icon):
		return invalid("некорректная иконка")
	}
	return nil
}

var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i",
	'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t",
	'у': "u", 'ф': "f", 'х': "h", 'ц': "c", 'ч': "ch", 'ш': "sh", 'щ': "sch", 'ъ': "", 'ы': "y", 'ь': "",
	'э': "e", 'ю': "yu", 'я': "ya",
}

// Slugify turns "Для дома" into "dlya-doma".
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case translit[r] != "":
			b.WriteString(translit[r])
			dash = false
		default:
			if _, ok := translit[r]; ok {
				continue // ъ, ь
			}
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 40 {
		out = strings.Trim(out[:40], "-")
	}
	return out
}
