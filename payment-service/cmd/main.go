package main

import (
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
	"luoou/payment-service/config"
)

func main() {
	config.Init()
	cfg := config.Global
	rdb := redis.NewClient(cfg.Redis)
	db := mysql.NewClient(cfg.Mysql)
}
