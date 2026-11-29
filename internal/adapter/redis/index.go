package redis

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type RedisIndex struct {
	client *redis.Client
}

func NewRedisIndex(client *redis.Client) *RedisIndex {
	return &RedisIndex{client: client}
}

func (r *RedisIndex) Search(ctx context.Context, query []string) ([]int, error) {
	prefixQuery := make([]string, 0, len(query))
	for _, word := range query {
		prefixQuery = append(prefixQuery, "index:"+word)
	}

	res, err := r.client.SInter(ctx, prefixQuery...).Result()
	if err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(res))
	for _, id := range res {
		num, err := strconv.Atoi(id)
		if err != nil {
			return nil, err
		}
		ids = append(ids, num)
	}

	return ids, nil
}

func (r *RedisIndex) Rebuild(ctx context.Context, movies map[string][]int) error {
	// clear index
	if err := clearByPrefix(ctx, r.client, "index"); err != nil {
		return err
	}

	_, err := r.client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for word, ids := range movies {
			members := make([]interface{}, len(ids))
			for i, id := range ids {
				members[i] = id
			}

			pipe.SAdd(ctx, "index:"+word, members...)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
