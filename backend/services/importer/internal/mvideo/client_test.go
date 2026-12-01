package mvideo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeStore(t *testing.T, limited bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "MVID_REGION_ID") {
			t.Errorf("region cookies missing")
		}
		if limited {
			w.WriteHeader(400)
			w.Write([]byte(`{"errors":["MVID_CITY_ID,bIPs,JSESSIONID cookie(s) should be passed in the request header"]}`))
			return
		}
		switch {
		case r.URL.Path == "/bff/products/v2/search":
			if r.URL.Query().Get("categoryIds") != "3967" {
				t.Errorf("category not passed: %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"success":true,"body":{"total":2,"products":["11","22"]}}`))
		case r.URL.Path == "/bff/product-details/list":
			w.Write([]byte(`{"success":true,"body":{"products":[
				{"productId":"22","name":"Наушники B","brandName":"Beta","image":"p/22.jpg","category":{"name":"Наушники"}},
				{"productId":"11","name":"Наушники A","brandName":"Alpha","images":["p/11.jpg"],"category":{"name":"Наушники"}}]}}`))
		case r.URL.Path == "/bff/products/prices":
			w.Write([]byte(`{"success":true,"body":{"materialPrices":[
				{"price":{"productId":"11","basePrice":12999,"salePrice":8999}},
				{"price":{"productId":"22","basePrice":4990,"salePrice":4990}}]}}`))
		case r.URL.Path == "/bff/product-details":
			w.Write([]byte(`{"success":true,"body":{"productId":"11","name":"Наушники A","nameTranslit":"naushniki-a","brandName":"Alpha",
				"description":"<p>Отличный <b>звук</b>.</p>","images":["p/11.jpg","p/11b.jpg"],"category":{"name":"Наушники"},
				"properties":{"key":[{"name":"Тип","value":"внутриканальные"}],
				"all":[{"name":"Звук","properties":[{"name":"Частота","value":"20","measure":"Гц"},{"name":"Пусто","value":""}]}]}}}`))
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestSearchAndDetails(t *testing.T) {
	srv := fakeStore(t, false)
	defer srv.Close()
	c := New(srv.URL, "https://img.example.com", "MVID_REGION_ID=1")
	c.gap = 0

	items, total, err := c.Search(context.Background(), "3967", "", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(items) != 2 || items[0].ID != "11" {
		t.Fatalf("search order/total wrong: %d %+v", total, items)
	}
	if items[0].Price != 899900 || items[0].OldPrice != 1299900 || items[1].OldPrice != 0 {
		t.Fatalf("prices wrong: %+v", items)
	}
	if items[0].Image != "https://img.example.com/p/11.jpg" {
		t.Fatalf("image url: %s", items[0].Image)
	}

	d, err := c.Details(context.Background(), "11")
	if err != nil {
		t.Fatal(err)
	}
	if d.Description != "Отличный звук." || len(d.Images) != 2 || d.URL != srv.URL+"/products/naushniki-a-11" {
		t.Fatalf("details wrong: %+v", d)
	}
	if len(d.Specs) != 1 || len(d.Specs[0].Items) != 1 || d.Specs[0].Items[0].Value != "20 Гц" {
		t.Fatalf("specs wrong: %+v", d.Specs)
	}
}

func TestLimitedIsReported(t *testing.T) {
	srv := fakeStore(t, true)
	defer srv.Close()
	c := New(srv.URL, "https://img.example.com", "MVID_REGION_ID=1")
	c.gap = 0
	if _, _, err := c.Search(context.Background(), "3967", "", 0, 20); !errors.Is(err, ErrLimited) {
		t.Fatalf("want ErrLimited, got %v", err)
	}
	if _, err := c.Details(context.Background(), "../etc"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bad id must be rejected, got %v", err)
	}
}
