package mysql

import "time"

// Config 定义了初始化 MySQL 客户端所需的配置
type Config struct {
	DSN             string        // Data Source Name, 例如: "user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
	MaxOpenConns    int           // 最大连接数 (MaxOpenConns)
	MaxIdleConns    int           // 最大空闲连接数 (MaxIdleConns)
	ConnMaxLifetime time.Duration // 连接可复用的最大时间 (ConnMaxLifetime)
}
