package contracts

type Category struct {
	ID    int64  `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Icon  string `json:"icon,omitempty"` // icon key rendered by the Mini App
	Sort  int    `json:"sort"`
	// ProductsCount is filled in the admin listing only.
	ProductsCount int `json:"products_count,omitempty"`
}

type Product struct {
	ID          int64    `json:"id"`
	CategoryID  int64    `json:"category_id"`
	Name        string   `json:"name"`
	Subtitle    string   `json:"subtitle,omitempty"`
	Description string   `json:"description,omitempty"`
	Price       int64    `json:"price"` // minor units (kopecks)
	OldPrice    int64    `json:"old_price,omitempty"`
	Icon        string   `json:"icon,omitempty"`      // icon key, used when there is no image
	ImageURL    string   `json:"image_url,omitempty"` // main photo (= Images[0])
	Images      []string `json:"images,omitempty"`    // photo gallery: /media/... or https URLs
	Gradient    []string `json:"gradient,omitempty"`  // two CSS colors for the card background
	Badge       string   `json:"badge,omitempty"`
	InStock     bool     `json:"in_stock"`
	IsActive    bool     `json:"is_active"` // hidden from the shop when false
	Sort        int      `json:"sort"`

	Brand  string      `json:"brand,omitempty"`
	Specs  []SpecGroup `json:"specs,omitempty"`  // characteristics grouped like on marketplaces
	Source string      `json:"source,omitempty"` // e.g. "mvideo:402803428" for imported products
}

type Spec struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SpecGroup struct {
	Name  string `json:"name"`
	Items []Spec `json:"items"`
}

// MediaFile is returned after an upload to the catalog media storage.
type MediaFile struct {
	URL string `json:"url"`
}

type CategoryList struct {
	Categories []Category `json:"categories"`
}

type ProductList struct {
	Products []Product `json:"products"`
}
