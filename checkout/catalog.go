package checkout

// Category groups products on the catalog screen.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Product is something the customer can buy. Prices are in cents so totals
// never pick up floating-point error.
type Product struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Detail     string `json:"detail"`
	CategoryID string `json:"categoryId"`
	PriceCents int64  `json:"priceCents"`
	// Barcode is the EAN-13 the item will be scanned by once scanning lands.
	Barcode string `json:"barcode"`
	// Image is the product photo, cut out on a transparent background, as a
	// path the frontend serves (frontend/public/products).
	Image string `json:"image"`
}

// Placeholder catalog: names, prices and barcodes are sample data, not a real
// bakery's range.
var sampleCategories = []Category{
	{ID: "bread", Name: "Bread"},
	{ID: "pastries", Name: "Pastries"},
	{ID: "sweets", Name: "Cakes & cookies"},
	{ID: "drinks", Name: "Drinks"},
}

var sampleProducts = []Product{
	{ID: "sourdough", Name: "Sourdough loaf", Detail: "800 g, rye starter", CategoryID: "bread", PriceCents: 650, Barcode: "2000000000015", Image: "/products/sourdough.webp"},
	{ID: "baguette", Name: "Baguette", Detail: "250 g, baked today", CategoryID: "bread", PriceCents: 280, Barcode: "2000000000022", Image: "/products/baguette.webp"},
	{ID: "rye", Name: "Dark rye bread", Detail: "700 g, with seeds", CategoryID: "bread", PriceCents: 590, Barcode: "2000000000039", Image: "/products/rye.webp"},
	{ID: "ciabatta", Name: "Ciabatta", Detail: "300 g, olive oil", CategoryID: "bread", PriceCents: 340, Barcode: "2000000000046", Image: "/products/ciabatta.webp"},
	{ID: "sandwich", Name: "Ham & cheese sandwich", Detail: "On sourdough", CategoryID: "bread", PriceCents: 595, Barcode: "2000000000053", Image: "/products/sandwich.webp"},

	{ID: "croissant", Name: "Butter croissant", Detail: "Laminated, all butter", CategoryID: "pastries", PriceCents: 325, Barcode: "2000000000060", Image: "/products/croissant.webp"},
	{ID: "pain-choc", Name: "Pain au chocolat", Detail: "Two dark chocolate bars", CategoryID: "pastries", PriceCents: 375, Barcode: "2000000000077", Image: "/products/pain-choc.webp"},
	{ID: "cinnamon", Name: "Cinnamon roll", Detail: "With cream cheese glaze", CategoryID: "pastries", PriceCents: 425, Barcode: "2000000000084", Image: "/products/cinnamon.webp"},
	{ID: "almond", Name: "Almond croissant", Detail: "Twice baked", CategoryID: "pastries", PriceCents: 450, Barcode: "2000000000091", Image: "/products/almond.webp"},
	{ID: "danish", Name: "Raspberry danish", Detail: "Custard and fruit", CategoryID: "pastries", PriceCents: 395, Barcode: "2000000000107", Image: "/products/danish.webp"},

	{ID: "donut", Name: "Glazed donut", Detail: "Vanilla glaze", CategoryID: "sweets", PriceCents: 225, Barcode: "2000000000114", Image: "/products/donut.webp"},
	{ID: "cookie", Name: "Chocolate chip cookie", Detail: "Brown butter", CategoryID: "sweets", PriceCents: 250, Barcode: "2000000000121", Image: "/products/cookie.webp"},
	{ID: "cheesecake", Name: "Cheesecake slice", Detail: "Baked, New York style", CategoryID: "sweets", PriceCents: 550, Barcode: "2000000000138", Image: "/products/cheesecake.webp"},
	{ID: "carrot", Name: "Carrot cake slice", Detail: "Walnuts, cream cheese", CategoryID: "sweets", PriceCents: 525, Barcode: "2000000000145", Image: "/products/carrot.webp"},
	{ID: "brownie", Name: "Fudge brownie", Detail: "Dark chocolate", CategoryID: "sweets", PriceCents: 350, Barcode: "2000000000152", Image: "/products/brownie.webp"},

	{ID: "coffee", Name: "Filter coffee", Detail: "12 oz", CategoryID: "drinks", PriceCents: 275, Barcode: "2000000000169", Image: "/products/coffee.webp"},
	{ID: "latte", Name: "Latte", Detail: "12 oz, whole milk", CategoryID: "drinks", PriceCents: 450, Barcode: "2000000000176", Image: "/products/latte.webp"},
	{ID: "milk", Name: "Fresh milk", Detail: "Whole, 500 ml bottle", CategoryID: "drinks", PriceCents: 325, Barcode: "2000000000183", Image: "/products/milk.webp"},
	{ID: "juice", Name: "Orange juice", Detail: "330 ml, fresh", CategoryID: "drinks", PriceCents: 395, Barcode: "2000000000190", Image: "/products/juice.webp"},
}
