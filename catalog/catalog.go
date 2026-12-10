// Package catalog is the contract between the control dashboard and the
// checkout kiosks: the shapes of categories and products, the rules a product
// must meet, the starting data, and the HTTP client kiosks fetch with.
package catalog

// DefaultPort is where the dashboard serves the catalog on the network.
const DefaultPort = 7420

// MaxPriceCents caps a single product's price at $9,999.99.
const MaxPriceCents int64 = 999_999

// Paths of the dashboard's read-only network API.
const (
	CatalogPath = "/api/v1/catalog"
	EventsPath  = "/api/v1/catalog/events"
	// MediaPrefix is where product photos are served, both by the dashboard
	// and by each kiosk to its own screen.
	MediaPrefix = "/media/products/"
)

// Category groups products on the kiosk's catalog screen.
type Category struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// Product is something the bakery sells. Prices are in cents so totals never
// pick up floating-point error.
type Product struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Detail     string `json:"detail"`
	CategoryID string `json:"categoryId"`
	PriceCents int64  `json:"priceCents"`
	// Barcode is an optional EAN-8 or EAN-13, unique across products.
	Barcode string `json:"barcode"`
	// Image is the photo's path, MediaPrefix + file name. Photos are cut out
	// on a transparent background.
	Image    string `json:"image"`
	OnSale   bool   `json:"onSale"`
	Position int    `json:"position"`
}

// Catalog is everything a kiosk needs to sell. Version goes up on every
// change, so kiosks can tell whether theirs is current.
type Catalog struct {
	Version    int64      `json:"version"`
	Categories []Category `json:"categories"`
	Products   []Product  `json:"products"`
}
