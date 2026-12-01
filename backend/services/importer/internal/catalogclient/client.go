// Package catalogclient creates imported products in the catalog service.
package catalogclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"shopbot/pkg/contracts"
	"shopbot/pkg/httpx"
)

type Client struct {
	api   *httpx.Client
	base  string
	token string
	http  *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		api:   httpx.NewClient(baseURL, token),
		base:  strings.TrimRight(baseURL, "/"),
		token: token,
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Create(ctx context.Context, p contracts.Product) (contracts.Product, error) {
	var out contracts.Product
	err := c.api.Do(ctx, http.MethodPost, "/v1/products", p, &out)
	return out, err
}

func (c *Client) Categories(ctx context.Context) ([]contracts.Category, error) {
	var out contracts.CategoryList
	err := c.api.Do(ctx, http.MethodGet, "/v1/categories?all=1", nil, &out)
	return out.Categories, err
}

// Imported maps sources ("mvideo:123") of products already in the catalog to their ids.
func (c *Client) Imported(ctx context.Context) (map[string]int64, error) {
	var out contracts.ProductList
	if err := c.api.Do(ctx, http.MethodGet, "/v1/products?all=1", nil, &out); err != nil {
		return nil, err
	}
	m := map[string]int64{}
	for _, p := range out.Products {
		if p.Source != "" {
			m[p.Source] = p.ID
		}
	}
	return m, nil
}

// Upload stores a photo in the catalog media storage and returns its URL.
func (c *Client) Upload(ctx context.Context, data []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/v1/media", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	if c.token != "" {
		req.Header.Set(httpx.InternalTokenHeader, c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("upload: %d %s", resp.StatusCode, body)
	}
	var f contracts.MediaFile
	if err := json.Unmarshal(body, &f); err != nil {
		return "", err
	}
	return f.URL, nil
}
