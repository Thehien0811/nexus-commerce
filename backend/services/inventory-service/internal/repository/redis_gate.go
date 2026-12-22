package repository

import (
	"context"
	"embed"
	"errors"
	fmt "fmt"

	"github.com/nexus-commerce/backend/pkg/kv"
	"github.com/nexus-commerce/backend/services/inventory-service/internal/domain"
)

//go:embed scripts/*.lua
var redisScripts embed.FS

var errRedisGateConflict = errors.New("redis reservation conflicts with an existing hold")

type RedisReservationGate struct {
	runner       kv.ScriptRunner
	reserveScript string
	releaseScript string
}

func NewRedisReservationGate(client kv.KV) (*RedisReservationGate, error) {
	runner, ok := client.(kv.ScriptRunner)
	if !ok {
		return nil, errors.New("redis client does not support Lua scripts")
	}
	reserveScript, err := redisScripts.ReadFile("scripts/reserve.lua")
	if err != nil {
		return nil, fmt.Errorf("read reserve script: %w", err)
	}
	releaseScript, err := redisScripts.ReadFile("scripts/release.lua")
	if err != nil {
		return nil, fmt.Errorf("read release script: %w", err)
	}
	return &RedisReservationGate{runner: runner, reserveScript: string(reserveScript), releaseScript: string(releaseScript)}, nil
}

func redisInventoryKeys(productID string) (string, string) {
	prefix := fmt.Sprintf("nexus:inventory:{%s}", productID)
	return prefix + ":available", prefix + ":holds"
}

func (g *RedisReservationGate) Reserve(ctx context.Context, orderID, productID string, quantity, available int32) (bool, error) {
	availableKey, holdsKey := redisInventoryKeys(productID)
	result, err := g.runner.Eval(ctx, g.reserveScript, []string{availableKey, holdsKey}, orderID, quantity, available)
	if err != nil {
		return false, err
	}
	switch result {
	case 1, 2:
		return true, nil
	case 0:
		return false, nil
	case -1:
		return false, domain.ErrReservationConflict
	default:
		return false, errors.New("redis rejected invalid reservation arguments")
	}
}

func (g *RedisReservationGate) Release(ctx context.Context, orderID, productID string, quantity int32) error {
	availableKey, holdsKey := redisInventoryKeys(productID)
	result, err := g.runner.Eval(ctx, g.releaseScript, []string{availableKey, holdsKey}, orderID, quantity)
	if err != nil {
		return err
	}
	if result < 0 {
		return domain.ErrReservationConflict
	}
	return nil
}

func (g *RedisReservationGate) Invalidate(ctx context.Context, productID string) error {
	availableKey, _ := redisInventoryKeys(productID)
	_, err := g.runner.Eval(ctx, `return redis.call('DEL', KEYS[1])`, []string{availableKey})
	return err
}
