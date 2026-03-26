package redis

import (
	"context"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

type Client struct {
	RDB          *redis.Client
	seckillStock *redis.Script
	incrStock    *redis.Script
}

func (c *Client) DecrStock(ctx context.Context, key1 string, key2 string, UserId string, now, start, end int64) (int, error) {
	res, err := c.seckillStock.Run(ctx, c.RDB, []string{key1, key2}, UserId, now, start, end).Int()
	return res, err
}

func (c *Client) IncrStock(ctx context.Context, key1 string, key2 string, UserId string) (int, error) {
	res, err := c.incrStock.Run(ctx, c.RDB, []string{key1, key2}, UserId, 1).Int()
	return res, err
}

func NewClient(cfg Config, opts ...Options) *Client {
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 50
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 5 * time.Second
	}

	for _, opt := range opts {
		opt(&cfg)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:        cfg.Addr,
		Password:    cfg.Password,
		PoolSize:    cfg.PoolSize,
		DialTimeout: cfg.DialTimeout,
	})

	log.Printf("[InfraClient] Initializing Redis at %s with PoolSize: %d", cfg.Addr, cfg.PoolSize)

	//加载钩子函数

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("[InfraClient] FATAL: Failed to connect to Redis: %v", err)
	}

	return &Client{
		RDB:          rdb,
		seckillStock: redis.NewScript(LuaSeckillStock),
		incrStock:    redis.NewScript(IncrStock),
	}
}
