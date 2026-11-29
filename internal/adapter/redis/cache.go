package redis

import (
	"context"
	"encoding/json"
	"errors"
	"go-homework/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (r *RedisCache) Get(ctx context.Context, query string) ([]domain.Result, error) {
	res, err := r.client.Get(ctx, "cache:"+query).Result()
	if errors.Is(err, redis.Nil) {
		return nil, domain.ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}

	var results []domain.Result
	if err := json.Unmarshal([]byte(res), &results); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *RedisCache) Set(ctx context.Context, query string, movies []domain.Result) error {
	movieJSON, err := json.Marshal(movies)
	if err != nil {
		return err
	}

	if err := r.client.Set(ctx, "cache:"+query, movieJSON, time.Hour).Err(); err != nil {
		return err
	}

	return nil
}

func (r *RedisCache) Clear(ctx context.Context) error {
	return clearByPrefix(ctx, r.client, "cache")
}
