package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"

	"meal-tracker/catalog-service/internal/model"
)

type ProductCache interface {
	GetProduct(ctx context.Context, id string) (*model.Product, bool, error)
	SetProduct(ctx context.Context, product *model.Product) error
}

type NoopProductCache struct{}

func NewNoopProductCache() *NoopProductCache {
	return &NoopProductCache{}
}

func (c *NoopProductCache) GetProduct(_ context.Context, _ string) (*model.Product, bool, error) {
	return nil, false, nil
}

func (c *NoopProductCache) SetProduct(_ context.Context, _ *model.Product) error {
	return nil
}

type RedisProductCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisProductCache(addr string, db int, ttl time.Duration) (*RedisProductCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisProductCache{
		client: client,
		ttl:    ttl,
	}, nil
}

func (c *RedisProductCache) GetProduct(ctx context.Context, id string) (*model.Product, bool, error) {
	value, err := c.client.Get(ctx, keyByID(id)).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var product model.Product
	if err := json.Unmarshal([]byte(value), &product); err != nil {
		return nil, false, err
	}

	return &product, true, nil
}

func (c *RedisProductCache) SetProduct(ctx context.Context, product *model.Product) error {
	body, err := json.Marshal(product)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, keyByID(product.ID.Hex()), body, c.ttl).Err()
}

func keyByID(id string) string {
	return "catalog:product:id:" + id
}
