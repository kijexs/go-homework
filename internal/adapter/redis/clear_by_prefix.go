package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func clearByPrefix(ctx context.Context, client *redis.Client, prefix string) error {
	var scanResult []string
	var cursor uint64
	var err error

	for {
		scanResult, cursor, err = client.Scan(ctx, cursor, prefix+":*", 0).Result()
		if err != nil {
			return fmt.Errorf("scan by cursor: %w", err)
		}

		if len(scanResult) > 0 {
			_, err = client.Del(ctx, scanResult...).Result()
			if err != nil {
				return fmt.Errorf("delete scan result: %w", err)
			}
		}

		if cursor == 0 {
			break
		}
	}

	return nil
}
