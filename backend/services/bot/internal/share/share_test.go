package share

import (
	"strings"
	"testing"

	"github.com/go-telegram/bot/models"
)

func TestLinksAndCard(t *testing.T) {
	b := New("shop_bot", true, "https://shop.example.com/", "Магазин")
	if got := b.Link(13); got != "https://t.me/shop_bot?startapp=p_13" {
		t.Fatalf("main app link = %s", got)
	}
	if got := New("shop_bot", false, "", "").Link(13); got != "https://t.me/shop_bot?start=p_13" {
		t.Fatalf("fallback link = %s", got)
	}
	if id, ok := ParseStartParam("p_42"); !ok || id != 42 {
		t.Fatalf("parse p_42 = %d %v", id, ok)
	}
	if _, ok := ParseStartParam("order_42"); ok {
		t.Fatal("order_42 is not a product")
	}

	photo, ok := b.Result(Product{ID: 13, Name: "Наушники <Pro>", Price: 899900, OldPrice: 1299900, Image: "/media/abc.jpg"}).(*models.InlineQueryResultPhoto)
	if !ok || photo.PhotoURL != "https://shop.example.com/media/abc.jpg" {
		t.Fatalf("photo card wrong: %+v", photo)
	}
	if !strings.Contains(photo.Caption, "Наушники &lt;Pro&gt;") || !strings.Contains(photo.Caption, "<s>12") {
		t.Fatalf("caption: %s", photo.Caption)
	}
	if _, ok := b.Result(Product{ID: 1, Name: "Без фото", Price: 100}).(*models.InlineQueryResultArticle); !ok {
		t.Fatal("product without photo must be a text card")
	}
}
