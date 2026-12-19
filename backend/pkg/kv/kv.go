package kv

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// KV is the small key/value abstraction used for refresh tokens and carts.
// The Redis implementation is used when REDIS_URL is configured; otherwise
// an in-memory implementation keeps local development friction-free.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Close() error
}

type memoryKV struct {
	mu   sync.RWMutex
	data map[string]entry
}

type entry struct {
	value   string
	expires time.Time
}

func NewMemory() KV { return &memoryKV{data: make(map[string]entry)} }

func (m *memoryKV) Get(_ context.Context, key string) (string, bool, error) {
	m.mu.RLock()
	e, ok := m.data[key]
	m.mu.RUnlock()
	if !ok {
		return "", false, nil
	}
	if !e.expires.IsZero() && time.Now().After(e.expires) {
		_ = m.Delete(context.Background(), key)
		return "", false, nil
	}
	return e.value, true, nil
}

func (m *memoryKV) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := entry{value: value}
	if ttl > 0 {
		e.expires = time.Now().Add(ttl)
	}
	m.data[key] = e
	return nil
}

func (m *memoryKV) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *memoryKV) Close() error { return nil }

type redisKV struct{ client *redis.Client }

func NewRedis(url string) (KV, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	c := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := c.Ping(ctx).Err(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &redisKV{client: c}, nil
}

func (r *redisKV) Get(ctx context.Context, key string) (string, bool, error) {
	v, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, true, nil
}

func (r *redisKV) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *redisKV) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *redisKV) Close() error { return r.client.Close() }

// Open connects to Redis when url is non-empty and reachable, otherwise it
// returns the in-memory fallback. The boolean reports whether Redis is active.
func Open(ctx context.Context, url string) (KV, bool) {
	if url == "" {
		return NewMemory(), false
	}
	store, err := NewRedis(url)
	if err != nil {
		return NewMemory(), false
	}
	if err := store.(*redisKV).client.Ping(ctx).Err(); err != nil {
		_ = store.Close()
		return NewMemory(), false
	}
	return store, true
}
