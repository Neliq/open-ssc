package catalog

import "embed"

//go:embed seed/*.webp
var seedPhotos embed.FS

// Seed returns the sample bakery catalog the dashboard starts with, and its
// photos keyed by the file name in each product's Image. Names, prices and
// barcodes are sample data; the photos are CC BY-NC 4.0 (see seed/CREDITS.md).
func Seed() (Catalog, map[string][]byte) {
	photos := map[string][]byte{}
	for _, p := range seedProducts {
		data, err := seedPhotos.ReadFile("seed/" + p.Image)
		if err == nil {
			photos[p.Image] = data
		}
	}
	return Catalog{Version: 1, Categories: append([]Category(nil), seedCategories...), Products: append([]Product(nil), seedProducts...)}, photos
}

var seedCategories = []Category{
	{ID: "bread", Name: "Bread", Position: 0},
	{ID: "pastries", Name: "Pastries", Position: 1},
	{ID: "sweets", Name: "Cakes & cookies", Position: 2},
	{ID: "drinks", Name: "Drinks", Position: 3},
}

var seedProducts = []Product{
	{ID: "sourdough", Name: "Sourdough loaf", Detail: "800 g, rye starter", CategoryID: "bread", PriceCents: 650, Barcode: "2000000000015", Image: "sourdough.webp", OnSale: true, Position: 0},
	{ID: "baguette", Name: "Baguette", Detail: "250 g, baked today", CategoryID: "bread", PriceCents: 280, Barcode: "2000000000022", Image: "baguette.webp", OnSale: true, Position: 1},
	{ID: "rye", Name: "Dark rye bread", Detail: "700 g, with seeds", CategoryID: "bread", PriceCents: 590, Barcode: "2000000000039", Image: "rye.webp", OnSale: true, Position: 2},
	{ID: "ciabatta", Name: "Ciabatta", Detail: "300 g, olive oil", CategoryID: "bread", PriceCents: 340, Barcode: "2000000000046", Image: "ciabatta.webp", OnSale: true, Position: 3},
	{ID: "sandwich", Name: "Ham & cheese sandwich", Detail: "On sourdough", CategoryID: "bread", PriceCents: 595, Barcode: "2000000000053", Image: "sandwich.webp", OnSale: true, Position: 4},
	{ID: "croissant", Name: "Butter croissant", Detail: "Laminated, all butter", CategoryID: "pastries", PriceCents: 325, Barcode: "2000000000060", Image: "croissant.webp", OnSale: true, Position: 5},
	{ID: "pain-choc", Name: "Pain au chocolat", Detail: "Two dark chocolate bars", CategoryID: "pastries", PriceCents: 375, Barcode: "2000000000077", Image: "pain-choc.webp", OnSale: true, Position: 6},
	{ID: "cinnamon", Name: "Cinnamon roll", Detail: "With cream cheese glaze", CategoryID: "pastries", PriceCents: 425, Barcode: "2000000000084", Image: "cinnamon.webp", OnSale: true, Position: 7},
	{ID: "almond", Name: "Almond croissant", Detail: "Twice baked", CategoryID: "pastries", PriceCents: 450, Barcode: "2000000000091", Image: "almond.webp", OnSale: true, Position: 8},
	{ID: "danish", Name: "Raspberry danish", Detail: "Custard and fruit", CategoryID: "pastries", PriceCents: 395, Barcode: "2000000000107", Image: "danish.webp", OnSale: true, Position: 9},
	{ID: "donut", Name: "Glazed donut", Detail: "Vanilla glaze", CategoryID: "sweets", PriceCents: 225, Barcode: "2000000000114", Image: "donut.webp", OnSale: true, Position: 10},
	{ID: "cookie", Name: "Chocolate chip cookie", Detail: "Brown butter", CategoryID: "sweets", PriceCents: 250, Barcode: "2000000000121", Image: "cookie.webp", OnSale: true, Position: 11},
	{ID: "cheesecake", Name: "Cheesecake slice", Detail: "Baked, New York style", CategoryID: "sweets", PriceCents: 550, Barcode: "2000000000138", Image: "cheesecake.webp", OnSale: true, Position: 12},
	{ID: "carrot", Name: "Carrot cake slice", Detail: "Walnuts, cream cheese", CategoryID: "sweets", PriceCents: 525, Barcode: "2000000000145", Image: "carrot.webp", OnSale: true, Position: 13},
	{ID: "brownie", Name: "Fudge brownie", Detail: "Dark chocolate", CategoryID: "sweets", PriceCents: 350, Barcode: "2000000000152", Image: "brownie.webp", OnSale: true, Position: 14},
	{ID: "coffee", Name: "Filter coffee", Detail: "12 oz", CategoryID: "drinks", PriceCents: 275, Barcode: "2000000000169", Image: "coffee.webp", OnSale: true, Position: 15},
	{ID: "latte", Name: "Latte", Detail: "12 oz, whole milk", CategoryID: "drinks", PriceCents: 450, Barcode: "2000000000176", Image: "latte.webp", OnSale: true, Position: 16},
	{ID: "milk", Name: "Fresh milk", Detail: "Whole, 500 ml bottle", CategoryID: "drinks", PriceCents: 325, Barcode: "2000000000183", Image: "milk.webp", OnSale: true, Position: 17},
	{ID: "juice", Name: "Orange juice", Detail: "330 ml, fresh", CategoryID: "drinks", PriceCents: 395, Barcode: "2000000000190", Image: "juice.webp", OnSale: true, Position: 18},
}
