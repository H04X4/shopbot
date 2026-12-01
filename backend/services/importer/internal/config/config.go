package config

import "shopbot/pkg/env"

type Config struct {
	HTTPAddr      string
	CatalogURL    string
	InternalToken string

	// M.Video storefront settings: prices and stock depend on the region.
	MVideoURL       string
	MVideoImagesURL string
	MVideoCookies   string

	DevonURL string // power tools
	LetuURL  string // cosmetics
}

func Load() Config {
	return Config{
		HTTPAddr:        env.String("HTTP_ADDR", ":8084"),
		CatalogURL:      env.String("CATALOG_URL", "http://localhost:8081"),
		InternalToken:   env.String("INTERNAL_TOKEN", ""),
		MVideoURL:       env.String("MVIDEO_URL", "https://www.mvideo.ru"),
		MVideoImagesURL: env.String("MVIDEO_IMAGES_URL", "https://img.mvideo.ru"),
		// Moscow by default.
		MVideoCookies: env.String("MVIDEO_COOKIES",
			"MVID_CITY_ID=CityCZ_975; MVID_REGION_ID=1; MVID_REGION_SHOP=S002; MVID_TIMEZONE_OFFSET=3"),
		DevonURL: env.String("DEVON_URL", "https://devonrussia.ru"),
		LetuURL:  env.String("LETU_URL", "https://www.letu.ru"),
	}
}
