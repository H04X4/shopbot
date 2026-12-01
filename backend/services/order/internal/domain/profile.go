package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"shopbot/pkg/contracts"
)

// ErrProfileRequired means the customer has not filled in delivery data yet.
var ErrProfileRequired = errors.New("Заполните данные для доставки в профиле")

var postcodeRe = regexp.MustCompile(`^\d{6}$`)

// NormalizeDelivery tidies up delivery data and checks it. Error messages
// are shown to the customer as is.
func NormalizeDelivery(d contracts.Delivery) (contracts.Delivery, error) {
	d.FullName = squeeze(d.FullName)
	d.City = squeeze(d.City)
	d.Address = squeeze(d.Address)
	d.Apartment = squeeze(d.Apartment)
	d.Postcode = strings.ReplaceAll(squeeze(d.Postcode), " ", "")
	d.Comment = strings.TrimSpace(d.Comment)

	phone, ok := NormalizePhone(d.Phone)
	switch {
	case !validName(d.FullName):
		return d, invalid("Укажите фамилию и имя полностью, например «Иванов Иван»")
	case !ok:
		return d, invalid("Проверьте номер телефона, например +7 999 123-45-67")
	case runes(d.City) < 2 || runes(d.City) > 60:
		return d, invalid("Укажите город")
	case runes(d.Address) < 4 || runes(d.Address) > 200:
		return d, invalid("Укажите улицу и дом")
	case runes(d.Apartment) > 20:
		return d, invalid("Квартира или офис — до 20 символов")
	case d.Postcode != "" && !postcodeRe.MatchString(d.Postcode):
		return d, invalid("Индекс — 6 цифр")
	case runes(d.Comment) > 300:
		return d, invalid("Комментарий для курьера — до 300 символов")
	}
	d.Phone = phone
	return d, nil
}

// DeliveryComplete reports whether an order can be shipped with this data.
func DeliveryComplete(d contracts.Delivery) bool {
	_, err := NormalizeDelivery(d)
	return err == nil
}

// NormalizePhone turns "8 (999) 123-45-67", "9991234567" or "+7 999…" into
// "+79991234567"; other countries are kept in international form.
func NormalizePhone(s string) (string, bool) {
	s = strings.TrimSpace(s)
	plus := strings.HasPrefix(s, "+")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case strings.ContainsRune(" ()-.+", r):
		default:
			return "", false
		}
	}
	d := b.String()
	switch {
	case len(d) == 11 && (d[0] == '7' || d[0] == '8' && !plus):
		return "+7" + d[1:], true
	case len(d) == 10 && d[0] == '9' && !plus:
		return "+7" + d, true
	case plus && len(d) >= 10 && len(d) <= 15 && d[0] != '0':
		return "+" + d, true
	}
	return "", false
}

// validName wants at least two words of letters (hyphens, apostrophes and
// dots allowed): "Иванов Иван", "Анна-Мария О'Нил".
func validName(s string) bool {
	if n := runes(s); n < 3 || n > 100 {
		return false
	}
	words := strings.Fields(s)
	if len(words) < 2 {
		return false
	}
	for _, w := range words {
		letters := 0
		for _, r := range w {
			switch {
			case unicode.IsLetter(r):
				letters++
			case r == '-' || r == '\'' || r == '’' || r == '.':
			default:
				return false
			}
		}
		if letters == 0 {
			return false
		}
	}
	return true
}

func invalid(msg string) error { return fmt.Errorf("%w: %s", ErrInvalidInput, msg) }

func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

func runes(s string) int { return utf8.RuneCountInString(s) }
