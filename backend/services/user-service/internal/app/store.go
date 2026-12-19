package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNotFound = errors.New("not found")

type Profile struct {
	UserID    string
	Email     string
	Name      string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Address struct {
	ID         string
	UserID     string
	Label      string
	FullName   string
	Phone      string
	Line1      string
	Line2      string
	City       string
	State      string
	PostalCode string
	Country    string
	IsDefault  bool
}

type Store interface {
	GetProfile(ctx context.Context, userID, email, name string) (Profile, error)
	UpdateProfile(ctx context.Context, userID, name, phone string) (Profile, error)
	ListAddresses(ctx context.Context, userID string) ([]Address, error)
	GetAddress(ctx context.Context, userID, addressID string) (Address, error)
	CreateAddress(ctx context.Context, a Address) (Address, error)
	UpdateAddress(ctx context.Context, a Address) (Address, error)
	DeleteAddress(ctx context.Context, userID, addressID string) error
	SetDefaultAddress(ctx context.Context, userID, addressID string) (Address, error)
}

type memoryStore struct {
	mu        sync.RWMutex
	profiles  map[string]Profile
	addresses map[string]Address
}

func NewMemoryStore() Store {
	return &memoryStore{profiles: map[string]Profile{}, addresses: map[string]Address{}}
}

func (m *memoryStore) GetProfile(_ context.Context, userID, email, name string) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[userID]
	if !ok {
		now := time.Now().UTC()
		p = Profile{UserID: userID, Email: email, Name: name, CreatedAt: now, UpdatedAt: now}
		m.profiles[userID] = p
	}
	return p, nil
}

func (m *memoryStore) UpdateProfile(_ context.Context, userID, name, phone string) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[userID]
	if !ok {
		return Profile{}, errNotFound
	}
	if name != "" {
		p.Name = name
	}
	p.Phone = phone
	p.UpdatedAt = time.Now().UTC()
	m.profiles[userID] = p
	return p, nil
}

func (m *memoryStore) ListAddresses(_ context.Context, userID string) ([]Address, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Address, 0)
	for _, a := range m.addresses {
		if a.UserID == userID {
			out = append(out, a)
		}
	}
	sortAddresses(out)
	return out, nil
}

func sortAddresses(list []Address) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0; j-- {
			a, b := list[j-1], list[j]
			if b.IsDefault && !a.IsDefault || (a.IsDefault == b.IsDefault && b.ID < a.ID) {
				list[j-1], list[j] = b, a
			} else {
				break
			}
		}
	}
}

func (m *memoryStore) GetAddress(_ context.Context, userID, addressID string) (Address, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.addresses[addressID]
	if !ok || a.UserID != userID {
		return Address{}, errNotFound
	}
	return a, nil
}

func (m *memoryStore) CreateAddress(_ context.Context, a Address) (Address, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	hasDefault := false
	for _, existing := range m.addresses {
		if existing.UserID == a.UserID && existing.IsDefault {
			hasDefault = true
			break
		}
	}
	if !hasDefault {
		a.IsDefault = true
	}
	if a.IsDefault {
		for id, existing := range m.addresses {
			if existing.UserID == a.UserID && existing.IsDefault {
				existing.IsDefault = false
				m.addresses[id] = existing
			}
		}
	}
	m.addresses[a.ID] = a
	return a, nil
}

func (m *memoryStore) UpdateAddress(_ context.Context, a Address) (Address, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.addresses[a.ID]
	if !ok || existing.UserID != a.UserID {
		return Address{}, errNotFound
	}
	if a.IsDefault {
		for id, other := range m.addresses {
			if other.UserID == a.UserID && other.IsDefault && id != a.ID {
				other.IsDefault = false
				m.addresses[id] = other
			}
		}
	}
	m.addresses[a.ID] = a
	return a, nil
}

func (m *memoryStore) DeleteAddress(_ context.Context, userID, addressID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.addresses[addressID]
	if !ok || a.UserID != userID {
		return errNotFound
	}
	delete(m.addresses, addressID)
	return nil
}

func (m *memoryStore) SetDefaultAddress(_ context.Context, userID, addressID string) (Address, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	target, ok := m.addresses[addressID]
	if !ok || target.UserID != userID {
		return Address{}, errNotFound
	}
	for id, other := range m.addresses {
		if other.UserID == userID {
			other.IsDefault = id == addressID
			m.addresses[id] = other
		}
	}
	return m.addresses[addressID], nil
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

func (p *pgStore) GetProfile(ctx context.Context, userID, email, name string) (Profile, error) {
	_, err := p.pool.Exec(ctx, `INSERT INTO profiles (user_id, email, name) VALUES ($1,$2,$3) ON CONFLICT (user_id) DO NOTHING`, userID, email, name)
	if err != nil {
		return Profile{}, err
	}
	var pr Profile
	err = p.pool.QueryRow(ctx, `SELECT user_id, email, name, phone, created_at, updated_at FROM profiles WHERE user_id=$1`, userID).
		Scan(&pr.UserID, &pr.Email, &pr.Name, &pr.Phone, &pr.CreatedAt, &pr.UpdatedAt)
	return pr, err
}

func (p *pgStore) UpdateProfile(ctx context.Context, userID, name, phone string) (Profile, error) {
	var pr Profile
	err := p.pool.QueryRow(ctx, `UPDATE profiles SET name = COALESCE(NULLIF($2,''), name), phone=$3, updated_at=NOW() WHERE user_id=$1
		RETURNING user_id, email, name, phone, created_at, updated_at`, userID, name, phone).
		Scan(&pr.UserID, &pr.Email, &pr.Name, &pr.Phone, &pr.CreatedAt, &pr.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, errNotFound
	}
	return pr, err
}

func (p *pgStore) ListAddresses(ctx context.Context, userID string) ([]Address, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,user_id,label,full_name,phone,line1,line2,city,state,postal_code,country,is_default FROM addresses WHERE user_id=$1 ORDER BY is_default DESC, created_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Address, 0)
	for rows.Next() {
		var a Address
		if err := rows.Scan(&a.ID, &a.UserID, &a.Label, &a.FullName, &a.Phone, &a.Line1, &a.Line2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (p *pgStore) GetAddress(ctx context.Context, userID, addressID string) (Address, error) {
	var a Address
	err := p.pool.QueryRow(ctx, `SELECT id,user_id,label,full_name,phone,line1,line2,city,state,postal_code,country,is_default FROM addresses WHERE user_id=$1 AND id=$2`, userID, addressID).
		Scan(&a.ID, &a.UserID, &a.Label, &a.FullName, &a.Phone, &a.Line1, &a.Line2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault)
	if errors.Is(err, pgx.ErrNoRows) {
		return Address{}, errNotFound
	}
	return a, err
}

func (p *pgStore) CreateAddress(ctx context.Context, a Address) (Address, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Address{}, err
	}
	defer tx.Rollback(ctx)
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM addresses WHERE user_id=$1`, a.UserID).Scan(&count); err != nil {
		return Address{}, err
	}
	if count == 0 {
		a.IsDefault = true
	}
	if a.IsDefault {
		if _, err := tx.Exec(ctx, `UPDATE addresses SET is_default=FALSE WHERE user_id=$1`, a.UserID); err != nil {
			return Address{}, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO addresses (id,user_id,label,full_name,phone,line1,line2,city,state,postal_code,country,is_default)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		a.ID, a.UserID, a.Label, a.FullName, a.Phone, a.Line1, a.Line2, a.City, a.State, a.PostalCode, a.Country, a.IsDefault)
	if err != nil {
		return Address{}, err
	}
	return a, tx.Commit(ctx)
}

func (p *pgStore) UpdateAddress(ctx context.Context, a Address) (Address, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Address{}, err
	}
	defer tx.Rollback(ctx)
	if a.IsDefault {
		if _, err := tx.Exec(ctx, `UPDATE addresses SET is_default=FALSE WHERE user_id=$1 AND id<>$2`, a.UserID, a.ID); err != nil {
			return Address{}, err
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE addresses SET label=$3, full_name=$4, phone=$5, line1=$6, line2=$7, city=$8, state=$9, postal_code=$10, country=$11, is_default=$12 WHERE id=$1 AND user_id=$2`,
		a.ID, a.UserID, a.Label, a.FullName, a.Phone, a.Line1, a.Line2, a.City, a.State, a.PostalCode, a.Country, a.IsDefault)
	if err != nil {
		return Address{}, err
	}
	if tag.RowsAffected() == 0 {
		return Address{}, errNotFound
	}
	return a, tx.Commit(ctx)
}

func (p *pgStore) DeleteAddress(ctx context.Context, userID, addressID string) error {
	tag, err := p.pool.Exec(ctx, `DELETE FROM addresses WHERE id=$1 AND user_id=$2`, addressID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func (p *pgStore) SetDefaultAddress(ctx context.Context, userID, addressID string) (Address, error) {
	a, err := p.GetAddress(ctx, userID, addressID)
	if err != nil {
		return Address{}, err
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Address{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE addresses SET is_default=(id=$2) WHERE user_id=$1`, userID, addressID); err != nil {
		return Address{}, err
	}
	a.IsDefault = true
	return a, tx.Commit(ctx)
}
