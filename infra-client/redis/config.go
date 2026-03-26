package redis

import "time"

// Config 定义了初始化 Redis 客户端所需的配置
type Config struct {
	Addr        string // Redis 地址 (e.g., "localhost:6379")
	Password    string
	PoolSize    int           // 连接池大小
	DialTimeout time.Duration // 连接超时
}
