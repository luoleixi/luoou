package redis

import "time"

type Options func(*Config)

// WithPoolSize 允许使用者设置连接池大小
func WithPoolSize(size int) Options {
	return func(c *Config) {
		c.PoolSize = size
	}
}

// WithDialTimeout 允许使用者设置拨号超时时间
func WithDialTimeout(t time.Duration) Options {
	return func(c *Config) {
		c.DialTimeout = t
	}
}
