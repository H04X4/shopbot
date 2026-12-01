package domain

import (
	"errors"
	"testing"

	"shopbot/pkg/contracts"
)

func TestNormalizePhone(t *testing.T) {
	cases := map[string]string{
		"+7 (999) 123-45-67": "+79991234567",
		"8 999 123 45 67":    "+79991234567",
		"9991234567":         "+79991234567",
		"79991234567":        "+79991234567",
		"+375 29 123-45-67":  "+375291234567",
		"123":                "",
		"8999123456a":        "",
	}
	for in, want := range cases {
		got, ok := NormalizePhone(in)
		if ok != (want != "") || got != want {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestNormalizeDelivery(t *testing.T) {
	good := contracts.Delivery{FullName: "Иванов  Иван Иванович", Phone: "89991234567", City: " Москва ", Address: "ул. Ленина, д. 1", Postcode: "101 000"}
	d, err := NormalizeDelivery(good)
	if err != nil {
		t.Fatal(err)
	}
	if d.FullName != "Иванов Иван Иванович" || d.City != "Москва" || d.Postcode != "101000" || d.Phone != "+79991234567" {
		t.Fatalf("not normalized: %+v", d)
	}

	for name, bad := range map[string]func(*contracts.Delivery){
		"one word name":  func(d *contracts.Delivery) { d.FullName = "Иван" },
		"digits in name": func(d *contracts.Delivery) { d.FullName = "Иван 007" },
		"bad phone":      func(d *contracts.Delivery) { d.Phone = "12-34" },
		"no city":        func(d *contracts.Delivery) { d.City = "" },
		"no address":     func(d *contracts.Delivery) { d.Address = "" },
		"bad postcode":   func(d *contracts.Delivery) { d.Postcode = "12345" },
	} {
		d := good
		bad(&d)
		if _, err := NormalizeDelivery(d); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: want ErrInvalidInput, got %v", name, err)
		}
	}
}

func TestAddressLine(t *testing.T) {
	d := contracts.Delivery{City: "Москва", Address: "ул. Ленина, 1", Apartment: "5", Postcode: "101000"}
	if got := d.AddressLine(); got != "Москва, ул. Ленина, 1, кв. 5, 101000" {
		t.Fatalf("AddressLine = %q", got)
	}
	d.Apartment = "офис 12"
	if got := d.AddressLine(); got != "Москва, ул. Ленина, 1, офис 12, 101000" {
		t.Fatalf("AddressLine = %q", got)
	}
	if got := contracts.PhoneLabel("+79991234567"); got != "+7 999 123-45-67" {
		t.Fatalf("PhoneLabel = %q", got)
	}
}
