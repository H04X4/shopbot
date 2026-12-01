// Package catalogclient talks to the catalog service: the order service never
// trusts prices sent by the client and always re-reads them from the catalog.
package catalogclient

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Client struct {
	http *httpx.Client
}

func New(baseURL, token string) *Client {
	return &Client{http: httpx.NewClient(baseURL, token)}
}

// Products returns the products with the given ids, keyed by id.
func (c *Client) Products(ctx context.Context, ids []int64) (map[int64]contracts.Product, error) {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	var out contracts.ProductList
	if err := c.http.Do(ctx, http.MethodGet, "/v1/products?ids="+strings.Join(parts, ","), nil, &out); err != nil {
		return nil, err
	}
	m := make(map[int64]contracts.Product, len(out.Products))
	for _, p := range out.Products {
		m[p.ID] = p
	}
	return m, nil
}
