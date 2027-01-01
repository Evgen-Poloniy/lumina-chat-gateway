// Package redis provides the Redis Pub/Sub transport adapter.
package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
)

// newClient creates a Redis client and verifies connectivity.
// The options override the settings taken from the application configuration.
func newClient(ctx context.Context, cfg *config.RedisConfig, opts ...Option) (*redis.Client, error) {
	options := &Options{
		addr:         cfg.Addr(),
		password:     cfg.Password,
		db:           cfg.DB,
		dialTimeout:  cfg.DialTimeout,
		readTimeout:  cfg.ReadTimeout,
		writeTimeout: cfg.WriteTimeout,
	}

	for _, opt := range opts {
		opt(options)
	}

	client := redis.NewClient(&redis.Options{
		Addr:         options.addr,
		Password:     options.password,
		DB:           options.db,
		DialTimeout:  options.dialTimeout,
		ReadTimeout:  options.readTimeout,
		WriteTimeout: options.writeTimeout,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()

		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return client, nil
}
