package domain

import (
	"errors"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Для дома":           "dlya-doma",
		"Гаджеты":            "gadzhety",
		"Аксессуары & Чехлы": "aksessuary-chehly",
		"  Sale 2026 ":       "sale-2026",
		"Объёмный":           "obemnyy",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeProduct(t *testing.T) {
	ok := Product{CategoryID: 1, Name: " Часы ", Price: 199000, Gradient: []string{"#E5F0EC", "#CDE2D9"}, Icon: "watch"}
	if err := NormalizeProduct(&ok); err != nil || ok.Name != "Часы" {
		t.Fatalf("valid product rejected: %v %+v", err, ok)
	}

	gallery := Product{CategoryID: 1, Name: "x", Price: 100, Images: []string{"/media/0123456789abcdef0123456789abcdef.jpg", " https://img.example.com/a.jpg "}}
	if err := NormalizeProduct(&gallery); err != nil || gallery.ImageURL != "/media/0123456789abcdef0123456789abcdef.jpg" || gallery.Images[1] != "https://img.example.com/a.jpg" {
		t.Fatalf("gallery not normalized: %v %+v", err, gallery)
	}

	bad := []Product{
		{CategoryID: 1, Name: "x", Price: 100, Images: []string{"/media/../../etc/passwd"}},
		{CategoryID: 1, Name: "x", Price: 100, Source: "bad source"},
		{CategoryID: 1, Name: "", Price: 100},
		{CategoryID: 1, Name: "x", Price: 0},
		{CategoryID: 1, Name: "x", Price: 100, OldPrice: 50},
		{CategoryID: 1, Name: "x", Price: 100, Gradient: []string{"red", "blue"}},
		{CategoryID: 1, Name: "x", Price: 100, ImageURL: "javascript:alert(1)"},
		{CategoryID: 0, Name: "x", Price: 100},
	}
	for i, p := range bad {
		if err := NormalizeProduct(&p); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("case %d: want ErrInvalidInput, got %v", i, err)
		}
	}
}
