package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type Client struct {
	rdb *redis.Client
}

func NewClient(cfg *Config) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("Could not connect to redis: %w", err)
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.rdb.Set(ctx, key, value, expiration).Err()
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

func (c *Client) GetAll(ctx context.Context, pattern string) (map[string]string, error) {
	keys, err := c.rdb.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("Could not get keys by pattern %s: %w", pattern, err)
	}

	if len(keys) == 0 {
		return make(map[string]string), nil
	}

	pipe := c.rdb.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("Could not execute GetAll pipeline: %w", err)
	}

	result := make(map[string]string, len(keys))
	for i, key := range keys {
		val, err := cmds[i].Result()
		if err != nil && err != redis.Nil {
			continue
		}
		if err != redis.Nil {
			result[key] = val
		}
	}

	return result, nil
}

func (c *Client) GetAllWithScan(ctx context.Context, pattern string) (map[string]string, error) {
	result := make(map[string]string)

	iter := c.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		val, err := c.rdb.Get(ctx, key).Result()
		if err != nil && err != redis.Nil {
			continue
		}
		if err != redis.Nil {
			result[key] = val
		}
	}

	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("Scan iteration error: %w", err)
	}

	return result, nil
}

func (c *Client) GetAllBySubstring(ctx context.Context, substring string) (map[string]string, error) {
	pattern := fmt.Sprintf("*%s*", substring)
	return c.GetAllWithScan(ctx, pattern)
}

func (c *Client) Del(ctx context.Context, keys ...string) error {
	return c.rdb.Del(ctx, keys...).Err()
}

func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.rdb.Exists(ctx, keys...).Result()
}
