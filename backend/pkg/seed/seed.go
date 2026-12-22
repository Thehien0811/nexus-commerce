// Package seed holds deterministic demo catalog data shared by the catalog
// and inventory services so both start with matching product identifiers.
package seed

import "github.com/google/uuid"

type Category struct {
	ID          string
	Name        string
	Slug        string
	Description string
	ImageURL    string
}

type Product struct {
	ID          string
	Name        string
	Slug        string
	Description string
	PriceCents  int64
	Currency    string
	ImageURL    string
	CategoryID  string
	SKU         string
	Featured    bool
	Stock       int32
	Threshold   int32
}

func ID(kind, key string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("nexus:"+kind+":"+key)).String()
}

var Categories = []Category{
	{ID: ID("category", "electronics"), Name: "Electronics", Slug: "electronics", Description: "Audio, wearables and everyday tech.", ImageURL: "https://images.unsplash.com/photo-1498049794561-7780e7231661?w=800&q=80"},
	{ID: ID("category", "apparel"), Name: "Apparel", Slug: "apparel", Description: "Considered essentials for every day.", ImageURL: "https://images.unsplash.com/photo-1445205170230-053b83016050?w=800&q=80"},
	{ID: ID("category", "home-living"), Name: "Home & Living", Slug: "home-living", Description: "Objects that make a house feel like home.", ImageURL: "https://images.unsplash.com/photo-1513694203232-719a280e022f?w=800&q=80"},
	{ID: ID("category", "accessories"), Name: "Accessories", Slug: "accessories", Description: "Bags, bottles and finishing touches.", ImageURL: "https://images.unsplash.com/photo-1523779917675-b6ed3a42a561?w=800&q=80"},
}

var Products = []Product{
	{ID: ID("product", "aurora-wireless-headphones"), Name: "Aurora Wireless Headphones", Slug: "aurora-wireless-headphones", Description: "Adaptive noise cancelling over-ear headphones with 40-hour battery life and spatial audio.", PriceCents: 24900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-AUR-001", Featured: true, Stock: 42, Threshold: 10},
	{ID: ID("product", "pulse-smart-watch"), Name: "Pulse Smart Watch", Slug: "pulse-smart-watch", Description: "Titanium smart watch with continuous health tracking, GPS and 7-day battery.", PriceCents: 32900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-PLS-002", Featured: true, Stock: 18, Threshold: 8},
	{ID: ID("product", "orbit-bluetooth-speaker"), Name: "Orbit Bluetooth Speaker", Slug: "orbit-bluetooth-speaker", Description: "Portable 360-degree speaker, water resistant with rich bass.", PriceCents: 8900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1608043152269-423dbba4e7e1?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-ORB-003", Featured: false, Stock: 64, Threshold: 12},
	{ID: ID("product", "linen-overshirt"), Name: "Linen Overshirt", Slug: "linen-overshirt", Description: "Relaxed-fit garment-dyed linen overshirt with corozo buttons.", PriceCents: 12800, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1596755094514-f87e34085b2c?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-LIN-004", Featured: true, Stock: 31, Threshold: 10},
	{ID: ID("product", "everyday-cotton-tee"), Name: "Everyday Cotton Tee", Slug: "everyday-cotton-tee", Description: "Heavyweight organic cotton t-shirt with a boxy modern cut.", PriceCents: 3200, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1521572163474-6864f9cf17ab?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-TEE-005", Featured: false, Stock: 120, Threshold: 20},
	{ID: ID("product", "terra-ceramic-mug-set"), Name: "Terra Ceramic Mug Set", Slug: "terra-ceramic-mug-set", Description: "Set of four hand-glazed stoneware mugs in warm earth tones.", PriceCents: 6400, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1514228742587-6b1558fcca3d?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-TER-006", Featured: true, Stock: 7, Threshold: 10},
	{ID: ID("product", "arc-desk-lamp"), Name: "Arc Desk Lamp", Slug: "arc-desk-lamp", Description: "Minimal aluminium task lamp with stepless dimming and warm light.", PriceCents: 7900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-ARC-007", Featured: false, Stock: 25, Threshold: 8},
	{ID: ID("product", "nomad-canvas-backpack"), Name: "Nomad Canvas Backpack", Slug: "nomad-canvas-backpack", Description: "Weatherproof waxed canvas backpack with padded 16-inch laptop sleeve.", PriceCents: 14500, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-NOM-008", Featured: false, Stock: 0, Threshold: 6},
	{ID: ID("product", "insulated-steel-bottle"), Name: "Insulated Steel Bottle", Slug: "insulated-steel-bottle", Description: "Double-wall vacuum insulated bottle keeps drinks cold for 24 hours.", PriceCents: 3800, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1602143407151-7111542de6e8?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-BTL-009", Featured: false, Stock: 5, Threshold: 10},
	{ID: ID("product", "nova-wireless-earbuds"), Name: "Nova Wireless Earbuds", Slug: "nova-wireless-earbuds", Description: "Compact wireless earbuds with active noise cancellation, clear calls, and a pocket charging case.", PriceCents: 9900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1606220945770-b5b6c2c55bf1?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-NOV-010", Featured: true, Stock: 55, Threshold: 12},
	{ID: ID("product", "ember-mechanical-keyboard"), Name: "Ember Mechanical Keyboard", Slug: "ember-mechanical-keyboard", Description: "Compact mechanical keyboard with tactile switches, a quiet typing feel, and USB-C connectivity.", PriceCents: 11900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-EMB-011", Featured: false, Stock: 28, Threshold: 8},
	{ID: ID("product", "atlas-wireless-mouse"), Name: "Atlas Wireless Mouse", Slug: "atlas-wireless-mouse", Description: "Ergonomic wireless mouse with adjustable precision, silent buttons, and a rechargeable battery.", PriceCents: 4900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1527814050087-3793815479db?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-ATL-012", Featured: false, Stock: 46, Threshold: 10},
	{ID: ID("product", "lumen-hd-webcam"), Name: "Lumen HD Webcam", Slug: "lumen-hd-webcam", Description: "Plug-and-play HD webcam with autofocus, privacy cover, and a built-in dual microphone.", PriceCents: 8500, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1587826080692-f439cd0b70da?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-LUM-013", Featured: false, Stock: 19, Threshold: 6},
	{ID: ID("product", "pocket-power-bank"), Name: "Pocket Power Bank", Slug: "pocket-power-bank", Description: "Slim 10,000 mAh power bank with USB-C fast charging and a battery level display.", PriceCents: 3900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1609091839311-d5365f9ff1c5?w=800&q=80", CategoryID: ID("category", "electronics"), SKU: "EL-PBK-014", Featured: false, Stock: 72, Threshold: 14},
	{ID: ID("product", "weekend-fleece-hoodie"), Name: "Weekend Fleece Hoodie", Slug: "weekend-fleece-hoodie", Description: "Soft brushed-cotton fleece hoodie with a relaxed fit and reinforced seams.", PriceCents: 7900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1556821840-3a63f95609a7?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-HOD-015", Featured: true, Stock: 38, Threshold: 10},
	{ID: ID("product", "trail-running-jacket"), Name: "Trail Running Jacket", Slug: "trail-running-jacket", Description: "Lightweight wind-resistant running jacket with reflective details and packable hood.", PriceCents: 15500, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1544923246-77307dd654cb?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-TRJ-016", Featured: false, Stock: 16, Threshold: 5},
	{ID: ID("product", "merino-crew-socks"), Name: "Merino Crew Socks", Slug: "merino-crew-socks", Description: "Breathable merino wool crew socks designed for comfortable everyday wear.", PriceCents: 1800, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1586350977771-b3b0abd50c82?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-SOC-017", Featured: false, Stock: 90, Threshold: 20},
	{ID: ID("product", "classic-chino-pants"), Name: "Classic Chino Pants", Slug: "classic-chino-pants", Description: "Straight-fit cotton chinos with a little stretch for comfortable daily wear.", PriceCents: 6900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1473966968600-fa801b869a1a?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-CHI-018", Featured: false, Stock: 27, Threshold: 8},
	{ID: ID("product", "canvas-low-top-sneakers"), Name: "Canvas Low-Top Sneakers", Slug: "canvas-low-top-sneakers", Description: "Everyday canvas sneakers with a cushioned footbed and durable rubber outsole.", PriceCents: 6200, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1525966222134-fcfa99b8ae77?w=800&q=80", CategoryID: ID("category", "apparel"), SKU: "AP-SNK-019", Featured: true, Stock: 33, Threshold: 9},
	{ID: ID("product", "cloud-knit-throw"), Name: "Cloud Knit Throw", Slug: "cloud-knit-throw", Description: "Soft textured knit throw blanket for adding a warm layer to a sofa or bed.", PriceCents: 8600, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1600210492486-724fe5c67fb0?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-THR-020", Featured: true, Stock: 22, Threshold: 6},
	{ID: ID("product", "pour-over-coffee-kit"), Name: "Pour-Over Coffee Kit", Slug: "pour-over-coffee-kit", Description: "Ceramic dripper and glass carafe set for making a smooth pour-over coffee at home.", PriceCents: 5400, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1495474472287-4d71bcdd2085?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-POU-021", Featured: false, Stock: 41, Threshold: 9},
	{ID: ID("product", "linen-duvet-cover"), Name: "Linen Duvet Cover", Slug: "linen-duvet-cover", Description: "Washed linen duvet cover with a breathable feel and natural textured finish.", PriceCents: 12900, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1631049307264-da0ec9d70304?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-DUV-022", Featured: false, Stock: 14, Threshold: 4},
	{ID: ID("product", "glazed-stoneware-vase"), Name: "Glazed Stoneware Vase", Slug: "glazed-stoneware-vase", Description: "Hand-finished stoneware vase with a softly rounded shape and satin glaze.", PriceCents: 4400, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1578500494198-246f612d3b3d?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-VAS-023", Featured: false, Stock: 26, Threshold: 7},
	{ID: ID("product", "wooden-desk-organizer"), Name: "Wooden Desk Organizer", Slug: "wooden-desk-organizer", Description: "Solid wood desk organizer with compartments for stationery, devices, and daily essentials.", PriceCents: 3600, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1497366754035-f200968a6e72?w=800&q=80", CategoryID: ID("category", "home-living"), SKU: "HM-ORG-024", Featured: false, Stock: 31, Threshold: 8},
	{ID: ID("product", "everyday-canvas-tote"), Name: "Everyday Canvas Tote", Slug: "everyday-canvas-tote", Description: "Roomy cotton canvas tote with reinforced handles and an inside pocket.", PriceCents: 2800, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1544816155-12df9643f363?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-TOT-025", Featured: false, Stock: 58, Threshold: 12},
	{ID: ID("product", "leather-card-wallet"), Name: "Leather Card Wallet", Slug: "leather-card-wallet", Description: "Slim leather wallet with quick-access card slots and a compact profile.", PriceCents: 4500, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1627123424574-724758594e93?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-WAL-026", Featured: false, Stock: 35, Threshold: 8},
	{ID: ID("product", "compact-travel-umbrella"), Name: "Compact Travel Umbrella", Slug: "compact-travel-umbrella", Description: "Lightweight folding umbrella with a wind-resistant frame and carry sleeve.", PriceCents: 3200, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1534274988757-a28bf1a57c17?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-UMB-027", Featured: false, Stock: 44, Threshold: 10},
	{ID: ID("product", "minimalist-sling-bag"), Name: "Minimalist Sling Bag", Slug: "minimalist-sling-bag", Description: "Hands-free everyday sling bag with adjustable strap and secure zip pockets.", PriceCents: 6700, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1590874103328-eac38a683ce7?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-SLI-028", Featured: true, Stock: 21, Threshold: 6},
	{ID: ID("product", "reusable-lunch-container"), Name: "Reusable Lunch Container", Slug: "reusable-lunch-container", Description: "Leak-resistant stainless steel lunch container with a removable divider.", PriceCents: 2600, Currency: "USD", ImageURL: "https://images.unsplash.com/photo-1547592180-85f173990554?w=800&q=80", CategoryID: ID("category", "accessories"), SKU: "AC-LUN-029", Featured: false, Stock: 63, Threshold: 14},
}
