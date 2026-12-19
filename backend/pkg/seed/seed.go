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
}
