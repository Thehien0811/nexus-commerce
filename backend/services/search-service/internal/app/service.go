package app

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CatalogClient is the narrow catalog dependency used to build and refresh
// the local search index.
type CatalogClient interface {
	ListProducts(ctx context.Context, in *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error)
}

type grpcCatalogClient struct {
	c catalogv1.CatalogServiceClient
}

// NewGRPCCatalogClient adapts the generated catalog client for search.
func NewGRPCCatalogClient(c catalogv1.CatalogServiceClient) CatalogClient {
	return grpcCatalogClient{c: c}
}

func (g grpcCatalogClient) ListProducts(ctx context.Context, in *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error) {
	return g.c.ListProducts(ctx, in)
}

type indexedProduct struct {
	product     *catalogv1.Product
	tokens      map[string]int
	nameLower   string
	skuLower    string
	categoryLow string
	descLower   string
}

// SearchServer serves full-text product search from an in-memory inverted
// index that is synchronised from the catalog service. Queries support token
// matching with prefix expansion and relevance ranking, filters and sorting.
// The index refreshes automatically after the configured TTL.
type SearchServer struct {
	searchv1.UnimplementedSearchServiceServer
	catalog CatalogClient
	ttl     time.Duration
	now     func() time.Time

	syncMu   sync.Mutex
	mu       sync.RWMutex
	index    []indexedProduct
	lastSync time.Time
}

func NewSearchServer(catalog CatalogClient) *SearchServer {
	return &SearchServer{
		catalog: catalog,
		ttl:     30 * time.Second,
		now:     func() time.Time { return time.Now() },
	}
}

const searchPageSize = 100

func tokenize(text string) []string {
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

func buildIndex(products []*catalogv1.Product) []indexedProduct {
	index := make([]indexedProduct, 0, len(products))
	for _, p := range products {
		if p == nil {
			continue
		}
		ip := indexedProduct{
			product:     p,
			tokens:      make(map[string]int),
			nameLower:   strings.ToLower(p.GetName()),
			skuLower:    strings.ToLower(p.GetSku()),
			categoryLow: strings.ToLower(p.GetCategoryName()),
			descLower:   strings.ToLower(p.GetDescription()),
		}
		addTokens := func(text string, weight int) {
			for _, tok := range tokenize(text) {
				if weight > ip.tokens[tok] {
					ip.tokens[tok] = weight
				}
			}
		}
		addTokens(p.GetName(), 5)
		addTokens(p.GetSku(), 4)
		addTokens(p.GetSlug(), 3)
		addTokens(p.GetCategoryName(), 2)
		addTokens(p.GetDescription(), 1)
		index = append(index, ip)
	}
	return index
}

func (s *SearchServer) fetchAll(ctx context.Context) ([]*catalogv1.Product, error) {
	all := make([]*catalogv1.Product, 0, searchPageSize)
	for page := 1; page <= 1000; page++ {
		res, err := s.catalog.ListProducts(ctx, &catalogv1.ListProductsRequest{
			Page: int32(page), PageSize: searchPageSize,
		})
		if err != nil {
			return nil, err
		}
		items := res.GetItems()
		all = append(all, items...)
		if len(items) == 0 || len(items) < searchPageSize {
			break
		}
		if res.GetTotal() > 0 && int64(len(all)) >= res.GetTotal() {
			break
		}
	}
	return all, nil
}

func (s *SearchServer) ensureIndex(ctx context.Context) error {
	s.mu.RLock()
	fresh := !s.lastSync.IsZero() && s.now().Sub(s.lastSync) < s.ttl
	s.mu.RUnlock()
	if fresh {
		return nil
	}

	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	s.mu.RLock()
	fresh = !s.lastSync.IsZero() && s.now().Sub(s.lastSync) < s.ttl
	hasIndex := !s.lastSync.IsZero()
	s.mu.RUnlock()
	if fresh {
		return nil
	}

	products, err := s.fetchAll(ctx)
	if err != nil {
		if hasIndex {
			// Serve the last known snapshot if the catalog is temporarily
			// unavailable, while retrying on the next request.
			return nil
		}
		return err
	}
	index := buildIndex(products)
	s.mu.Lock()
	s.index = index
	s.lastSync = s.now()
	s.mu.Unlock()
	return nil
}

func scoreMatch(ip indexedProduct, queryTokens []string, queryLower string) (int, bool) {
	score := 0
	for _, qt := range queryTokens {
		best := 0
		for tok, weight := range ip.tokens {
			switch {
			case tok == qt:
				if weight*3 > best {
					best = weight * 3
				}
			case strings.HasPrefix(tok, qt):
				if weight*2 > best {
					best = weight * 2
				}
			}
		}
		if best == 0 {
			return 0, false
		}
		score += best
	}
	switch {
	case ip.skuLower == queryLower:
		score += 80
	case ip.nameLower == queryLower:
		score += 100
	case strings.Contains(ip.nameLower, queryLower):
		score += 30
	case strings.HasPrefix(ip.skuLower, queryLower):
		score += 40
	case strings.Contains(ip.categoryLow, queryLower):
		score += 10
	case strings.Contains(ip.descLower, queryLower):
		score += 5
	}
	return score, true
}

type scoredProduct struct {
	product *catalogv1.Product
	score   int
}

func (s *SearchServer) SearchProducts(ctx context.Context, req *searchv1.SearchRequest) (*catalogv1.ProductsResponse, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	size := int(req.GetPageSize())
	if size < 1 {
		size = 12
	}
	if size > 100 {
		size = 100
	}
	if err := s.ensureIndex(ctx); err != nil {
		return nil, status.Error(codes.Unavailable, "search backend unavailable")
	}

	query := strings.TrimSpace(req.GetQuery())
	queryLower := strings.ToLower(query)
	queryTokens := tokenize(query)
	minPrice := req.GetMinPriceCents()
	maxPrice := req.GetMaxPriceCents()
	categoryID := strings.TrimSpace(req.GetCategoryId())
	sortKey := strings.ToLower(strings.TrimSpace(req.GetSort()))

	s.mu.RLock()
	index := s.index
	s.mu.RUnlock()

	matches := make([]scoredProduct, 0, len(index))
	for _, ip := range index {
		p := ip.product
		if categoryID != "" && p.GetCategoryId() != categoryID {
			continue
		}
		if minPrice > 0 && p.GetPriceCents() < minPrice {
			continue
		}
		if maxPrice > 0 && p.GetPriceCents() > maxPrice {
			continue
		}
		score := 0
		if len(queryTokens) > 0 {
			var ok bool
			score, ok = scoreMatch(ip, queryTokens, queryLower)
			if !ok {
				continue
			}
		}
		matches = append(matches, scoredProduct{product: p, score: score})
	}

	nameLess := func(a, b *catalogv1.Product) bool {
		return strings.ToLower(a.GetName()) < strings.ToLower(b.GetName())
	}
	sort.SliceStable(matches, func(i, j int) bool {
		a, b := matches[i], matches[j]
		switch sortKey {
		case "price_asc":
			if a.product.GetPriceCents() != b.product.GetPriceCents() {
				return a.product.GetPriceCents() < b.product.GetPriceCents()
			}
			return nameLess(a.product, b.product)
		case "price_desc":
			if a.product.GetPriceCents() != b.product.GetPriceCents() {
				return a.product.GetPriceCents() > b.product.GetPriceCents()
			}
			return nameLess(a.product, b.product)
		case "name_asc":
			return nameLess(a.product, b.product)
		case "name_desc":
			if a.product.GetName() != b.product.GetName() {
				return strings.ToLower(a.product.GetName()) > strings.ToLower(b.product.GetName())
			}
			return a.product.GetId() < b.product.GetId()
		case "newest":
			if a.product.GetCreatedAt() != b.product.GetCreatedAt() {
				return a.product.GetCreatedAt() > b.product.GetCreatedAt()
			}
			return nameLess(a.product, b.product)
		case "featured":
			if a.product.GetFeatured() != b.product.GetFeatured() {
				return a.product.GetFeatured()
			}
			return nameLess(a.product, b.product)
		}
		if len(queryTokens) > 0 && a.score != b.score {
			return a.score > b.score
		}
		if a.product.GetFeatured() != b.product.GetFeatured() {
			return a.product.GetFeatured()
		}
		return nameLess(a.product, b.product)
	})

	total := int64(len(matches))
	start := (page - 1) * size
	if start >= len(matches) {
		return &catalogv1.ProductsResponse{Items: []*catalogv1.Product{}, Total: total, Page: int32(page), PageSize: int32(size)}, nil
	}
	end := start + size
	if end > len(matches) {
		end = len(matches)
	}
	items := make([]*catalogv1.Product, 0, end-start)
	for _, m := range matches[start:end] {
		items = append(items, m.product)
	}
	return &catalogv1.ProductsResponse{Items: items, Total: total, Page: int32(page), PageSize: int32(size)}, nil
}
