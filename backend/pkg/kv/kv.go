package kv

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// KV is the small Redis-backed key/value abstraction retained for optional cache integrations.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Close() error
}

// ScriptRunner executes an atomic Redis Lua script.
type ScriptRunner interface {
	Eval(ctx context.Context, script string, keys []string, args ...any) (int64, error)
}

type redisKV struct{ client *redis.Client }

func NewRedis(url string) (KV, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	c := redis.NewClient(opts)
	return &redisKV{client: c}, nil
}

func (r *redisKV) Eval(ctx context.Context, script string, keys []string, args ...any) (int64, error) {
	return r.client.Eval(ctx, script, keys, args...).Int64()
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

// Open connects to Redis. It returns nil and false when Redis is not configured or reachable.
func Open(ctx context.Context, url string) (KV, bool) {
	if url == "" {
		return nil, false
	}
	store, err := NewRedis(url)
	if err != nil {
		return nil, false
	}
	if err := store.(*redisKV).client.Ping(ctx).Err(); err != nil {
		_ = store.Close()
		return nil, false
	}
	return store, true
}
