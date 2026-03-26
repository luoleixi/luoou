package mysql

import "time"

type Options func(*Config)

// WithMaxOpenConns 允许使用者设置最大连接数
func WithMaxOpenConns(n int) Options {
	return func(c *Config) {
		c.MaxOpenConns = n
	}
}

// WithConnMaxLifetime 允许使用者设置连接最大生命周期
func WithConnMaxLifetime(t time.Duration) Options {
	return func(c *Config) {
		c.ConnMaxLifetime = t
	}
}
