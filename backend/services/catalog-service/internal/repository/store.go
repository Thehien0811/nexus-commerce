package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/nexus-commerce/backend/services/catalog-service/internal/domain"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Category = domain.Category
type Product = domain.Product
type Filter = domain.Filter
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
var errConflict = domain.ErrConflict
var errInUse = domain.ErrInUse
var errInvalid = domain.ErrInvalid

func validateProduct(p Product) error {
	if p.Name == "" || p.Slug == "" || p.SKU == "" {
		return errors.New("name, slug and sku are required")
	}
	if p.PriceCents <= 0 {
		return errors.New("price must be greater than zero")
	}
	return nil
}

func validateCategory(c Category) error {
	if c.Name == "" || c.Slug == "" {
		return errors.New("name and slug are required")
	}
	return nil
}

func normalizePaging(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 12
	}
	if size > 100 {
		size = 100
	}
	return page, size
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

func (p *pgStore) ListProducts(ctx context.Context, f Filter) ([]Product, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.CategoryID != "" {
		add("p.category_id = $%d", f.CategoryID)
	}
	if f.CategorySlug != "" {
		add("c.slug = $%d", f.CategorySlug)
	}
	if f.FeaturedOnly {
		where = append(where, "p.featured = TRUE")
	}
	if f.MinPriceCents > 0 {
		add("p.price_cents >= $%d", f.MinPriceCents)
	}
	if f.MaxPriceCents > 0 {
		add("p.price_cents <= $%d", f.MaxPriceCents)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		n := len(args)
		where = append(where, fmt.Sprintf("(LOWER(p.name) LIKE $%d OR LOWER(p.description) LIKE $%d OR LOWER(p.sku) LIKE $%d)", n, n, n))
	}
	if len(f.IDs) > 0 {
		args = append(args, f.IDs)
		where = append(where, fmt.Sprintf("p.id = ANY($%d)", len(args)))
	}
	order := "p.featured DESC, p.name ASC"
	switch f.Sort {
	case "price_asc":
		order = "p.price_cents ASC"
	case "price_desc":
		order = "p.price_cents DESC"
	case "name_asc":
		order = "p.name ASC"
	case "name_desc":
		order = "p.name DESC"
	case "newest":
		order = "p.created_at DESC"
	}
	page, size := normalizePaging(f.Page, f.PageSize)
	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products p JOIN categories c ON c.id=p.category_id WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	q := fmt.Sprintf(`SELECT p.id,p.name,p.slug,p.description,p.price_cents,p.currency,p.image_url,p.category_id,c.name,p.sku,p.featured,p.created_at,p.updated_at
		FROM products p JOIN categories c ON c.id=p.category_id WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		whereSQL, order, len(args)-1, len(args))
	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Product, 0)
	for rows.Next() {
		pr, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, pr)
	}
	return items, total, rows.Err()
}

type rowScanner interface{ Scan(dest ...any) error }

func scanProduct(row rowScanner) (Product, error) {
	var pr Product
	err := row.Scan(&pr.ID, &pr.Name, &pr.Slug, &pr.Description, &pr.PriceCents, &pr.Currency, &pr.ImageURL, &pr.CategoryID, &pr.CategoryName, &pr.SKU, &pr.Featured, &pr.CreatedAt, &pr.UpdatedAt)
	return pr, err
}

const productColumns = `p.id,p.name,p.slug,p.description,p.price_cents,p.currency,p.image_url,p.category_id,c.name,p.sku,p.featured,p.created_at,p.updated_at`

func (p *pgStore) GetProduct(ctx context.Context, id, slug string) (Product, error) {
	q := `SELECT ` + productColumns + ` FROM products p JOIN categories c ON c.id=p.category_id WHERE p.id=$1`
	arg := id
	if slug != "" {
		q = `SELECT ` + productColumns + ` FROM products p JOIN categories c ON c.id=p.category_id WHERE p.slug=$1`
		arg = slug
	}
	pr, err := scanProduct(p.pool.QueryRow(ctx, q, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, errNotFound
	}
	return pr, err
}

func (p *pgStore) CreateProduct(ctx context.Context, pr Product) (Product, error) {
	if err := validateProduct(pr); err != nil {
		return Product{}, fmt.Errorf("%w: %s", errInvalid, err.Error())
	}
	if pr.Currency == "" {
		pr.Currency = "USD"
	}
	now := time.Now().UTC()
	pr.CreatedAt, pr.UpdatedAt = now, now
	_, err := p.pool.Exec(ctx, `INSERT INTO products (id,name,slug,description,price_cents,currency,image_url,category_id,sku,featured,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		pr.ID, pr.Name, pr.Slug, pr.Description, pr.PriceCents, pr.Currency, pr.ImageURL, pr.CategoryID, pr.SKU, pr.Featured, pr.CreatedAt, pr.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, errConflict
		}
		if isForeignKeyViolation(err) {
			return Product{}, fmt.Errorf("%w: category not found", errInvalid)
		}
		return Product{}, err
	}
	c, err := p.GetCategory(ctx, pr.CategoryID, "")
	if err != nil {
		return Product{}, err
	}
	pr.CategoryName = c.Name
	return pr, nil
}

func (p *pgStore) UpdateProduct(ctx context.Context, pr Product) (Product, error) {
	if err := validateProduct(pr); err != nil {
		return Product{}, fmt.Errorf("%w: %s", errInvalid, err.Error())
	}
	if pr.Currency == "" {
		pr.Currency = "USD"
	}
	tag, err := p.pool.Exec(ctx, `UPDATE products SET name=$2, slug=$3, description=$4, price_cents=$5, currency=$6, image_url=$7, category_id=$8, sku=$9, featured=$10, updated_at=NOW() WHERE id=$1`,
		pr.ID, pr.Name, pr.Slug, pr.Description, pr.PriceCents, pr.Currency, pr.ImageURL, pr.CategoryID, pr.SKU, pr.Featured)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, errConflict
		}
		if isForeignKeyViolation(err) {
			return Product{}, fmt.Errorf("%w: category not found", errInvalid)
		}
		return Product{}, err
	}
	if tag.RowsAffected() == 0 {
		return Product{}, errNotFound
	}
	return p.GetProduct(ctx, pr.ID, "")
}

func (p *pgStore) DeleteProduct(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func (p *pgStore) CountProducts(ctx context.Context) (int64, error) {
	var n int64
	err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&n)
	return n, err
}

func (p *pgStore) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := p.pool.Query(ctx, `SELECT c.id,c.name,c.slug,c.description,c.image_url,c.created_at,c.updated_at,COUNT(p.id)
		FROM categories c LEFT JOIN products p ON p.category_id=c.id GROUP BY c.id ORDER BY c.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func scanCategory(row rowScanner) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.ImageURL, &c.CreatedAt, &c.UpdatedAt, &c.ProductCount)
	return c, err
}

func (p *pgStore) GetCategory(ctx context.Context, id, slug string) (Category, error) {
	q := `SELECT c.id,c.name,c.slug,c.description,c.image_url,c.created_at,c.updated_at,
		(SELECT COUNT(*) FROM products p WHERE p.category_id=c.id) FROM categories c WHERE c.id=$1`
	arg := id
	if slug != "" {
		q = `SELECT c.id,c.name,c.slug,c.description,c.image_url,c.created_at,c.updated_at,
			(SELECT COUNT(*) FROM products p WHERE p.category_id=c.id) FROM categories c WHERE c.slug=$1`
		arg = slug
	}
	c, err := scanCategory(p.pool.QueryRow(ctx, q, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, errNotFound
	}
	return c, err
}

func (p *pgStore) CreateCategory(ctx context.Context, c Category) (Category, error) {
	if err := validateCategory(c); err != nil {
		return Category{}, fmt.Errorf("%w: %s", errInvalid, err.Error())
	}
	now := time.Now().UTC()
	c.CreatedAt, c.UpdatedAt = now, now
	_, err := p.pool.Exec(ctx, `INSERT INTO categories (id,name,slug,description,image_url,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		c.ID, c.Name, c.Slug, c.Description, c.ImageURL, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return Category{}, errConflict
		}
		return Category{}, err
	}
	return c, nil
}

func (p *pgStore) UpdateCategory(ctx context.Context, c Category) (Category, error) {
	if err := validateCategory(c); err != nil {
		return Category{}, fmt.Errorf("%w: %s", errInvalid, err.Error())
	}
	tag, err := p.pool.Exec(ctx, `UPDATE categories SET name=$2, slug=$3, description=$4, image_url=$5, updated_at=NOW() WHERE id=$1`,
		c.ID, c.Name, c.Slug, c.Description, c.ImageURL)
	if err != nil {
		if isUniqueViolation(err) {
			return Category{}, errConflict
		}
		return Category{}, err
	}
	if tag.RowsAffected() == 0 {
		return Category{}, errNotFound
	}
	return p.GetCategory(ctx, c.ID, "")
}

func (p *pgStore) DeleteCategory(ctx context.Context, id string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM categories WHERE id=$1`, id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return errInUse
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	for err != nil {
		if s, ok := err.(interface{ SQLState() string }); ok {
			return s.SQLState() == "23505"
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			break
		}
		err = u.Unwrap()
	}
	return false
}

func isForeignKeyViolation(err error) bool {
	for err != nil {
		if s, ok := err.(interface{ SQLState() string }); ok {
			return s.SQLState() == "23503"
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			break
		}
		err = u.Unwrap()
	}
	return false
}
