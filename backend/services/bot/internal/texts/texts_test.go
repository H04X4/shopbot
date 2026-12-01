package texts

import (
	"strings"
	"testing"
	"time"

	"shopbot/pkg/contracts"
)

func TestMoney(t *testing.T) {
	cases := map[int64]string{
		0:         "0\u00a0₽",
		99000:     "990\u00a0₽",
		1299000:   "12\u00a0990\u00a0₽",
		123456789: "1\u00a0234\u00a0567,89\u00a0₽",
	}
	for in, want := range cases {
		if got := Money(in, "RUB"); got != want {
			t.Errorf("Money(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestAdminCardEscapesAndFormats(t *testing.T) {
	loc, _ := time.LoadLocation("Europe/Moscow")
	tx := New(loc, "МСК", "Shop")
	o := contracts.Order{
		Code:      "K7F2QX",
		Customer:  contracts.Customer{ID: 987654321, Username: "ivan", FirstName: "<Иван>"},
		Items:     []contracts.OrderItem{{Name: "Наушники", Quantity: 1}},
		Total:     1299000,
		Currency:  "RUB",
		Status:    contracts.StatusAwaitingRequisites,
		CreatedAt: time.Date(2026, 10, 17, 11, 20, 0, 0, time.UTC),
	}
	card := tx.AdminCard(o)
	for _, want := range []string{
		"<b>Новый заказ #K7F2QX</b>",
		"Покупатель: @ivan (ID: <code>987654321</code>)",
		"Имя: &lt;Иван&gt;",
		"Товар: Наушники (1 шт.)",
		"Статус: <b>Ожидает реквизитов</b>",
		"17.10 в 14:20",
	} {
		if !strings.Contains(card, want) {
			t.Errorf("card misses %q:\n%s", want, card)
		}
	}
}

func TestCardShowsPromoDiscount(t *testing.T) {
	loc, _ := time.LoadLocation("Europe/Moscow")
	tx := New(loc, "МСК", "Shop")
	o := contracts.Order{
		Code: "K7F2QX", Items: []contracts.OrderItem{{Name: "Часы", Quantity: 1}}, Currency: "RUB",
		Subtotal: 1599000, Discount: 159900, Total: 1439100, PromoCode: "WELCOME10",
		Status: contracts.StatusAwaitingRequisites,
	}
	for _, msg := range []string{tx.AdminCard(o), tx.ClientOrderCreated(o)} {
		if !strings.Contains(msg, "<s>15\u00a0990\u00a0₽</s> <b>14\u00a0391\u00a0₽</b>") || !strings.Contains(msg, "<code>WELCOME10</code> (−1\u00a0599\u00a0₽)") {
			t.Fatalf("discount missing:\n%s", msg)
		}
	}
}

func TestClientRequisitesShowsTimer(t *testing.T) {
	loc, _ := time.LoadLocation("Europe/Moscow")
	tx := New(loc, "МСК", "Shop")
	now := time.Date(2026, 10, 17, 11, 20, 0, 0, time.UTC)
	deadline := now.Add(15 * time.Minute)
	o := contracts.Order{
		Code: "K7F2QX", Total: 99000, Currency: "RUB", Status: contracts.StatusAwaitingPayment,
		Requisites: "Карта 2200 <0000>", PaymentDeadline: &deadline, UpdatedAt: now,
	}
	msg := tx.ClientRequisites(o)
	for _, want := range []string{"<pre>Карта 2200 &lt;0000&gt;</pre>", "<b>15 мин.</b>", "до <b>14:35 МСК</b>", "PDF"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message misses %q:\n%s", want, msg)
		}
	}
}

func TestAdminCardShowsDelivery(t *testing.T) {
	tx := New(time.UTC, "", "Shop")
	o := contracts.Order{
		Code:     "K7F2QX",
		Customer: contracts.Customer{ID: 1, Username: "ivan"},
		Items:    []contracts.OrderItem{{Name: "Наушники", Quantity: 1}},
		Total:    1299000,
		Currency: "RUB",
		Status:   contracts.StatusAwaitingRequisites,
		Delivery: &contracts.Delivery{
			FullName: "Иванов Иван", Phone: "+79991234567", City: "Москва", Address: "ул. Ленина, 1",
			Apartment: "5", Comment: "Домофон <25>",
		},
	}
	card := tx.AdminCard(o)
	for _, want := range []string{
		"Получатель: Иванов Иван",
		"Телефон: <code>+7 999 123-45-67</code>",
		"Адрес: Москва, ул. Ленина, 1, кв. 5",
		"Курьеру: <i>Домофон &lt;25&gt;</i>",
	} {
		if !strings.Contains(card, want) {
			t.Errorf("card has no %q:\n%s", want, card)
		}
	}
	if !strings.Contains(tx.ClientOrderCreated(o), "Доставка: Москва, ул. Ленина, 1, кв. 5") {
		t.Error("customer message has no delivery address")
	}
}
