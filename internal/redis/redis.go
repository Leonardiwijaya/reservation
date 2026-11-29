package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func NewRedis(
	ctx context.Context,
	addr string,
	password string,
	db int,
) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		if closeErr := client.Close(); closeErr != nil {
			return nil, fmt.Errorf(
				"redis ping failed: %w (close error: %v)",
				err,
				closeErr,
			)
		}

		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return client, nil
}
