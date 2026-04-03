package main

import (
	"log"
	"net/http"
	"time"

	"luoou/infra-client/mq"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
	"luoou/payment-service/config"
	"luoou/payment-service/internal/client"
	"luoou/payment-service/internal/repository"
	"luoou/payment-service/internal/service"
	"luoou/payment-service/router"
)

func main() {
	// 1. 初始化配置
	config.Init()
	cfg := config.Global

	// 1.5 初始化 ID 生成器
	//utils.InitIdGenerator(1)

	// 2. 初始化基础设施 (MySQL, Redis)
	db := mysql.NewClient(cfg.Mysql)
	_ = redis.NewClient(cfg.Redis) // Redis 在当前支付逻辑中可能作为分布式锁或缓存备用

	// 3. 初始化 Kafka 生产者
	producer, err := mq.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer producer.Close()

	// 4. 初始化外部服务客户端 (Order Service)
	orderClient := client.NewOrderClient()
	orderClient.BaseURL = "http://localhost:8080" // 订单服务默认地址
	orderClient.Client = &http.Client{Timeout: 5 * time.Second}

	// 5. 按依赖关系初始化各层组件
	// Repository 需要 DB 和 Producer 发送支付成功通知
	repo := repository.NewPaymentRepository(db, producer, &cfg.Payment)

	// AlipayService 需要配置、OrderClient（用于验签时核实订单）和 Repo
	alipaySvc := service.NewAlipayService(&cfg.AlipayConfig, orderClient, repo)
	if alipaySvc == nil {
		log.Fatal("Failed to initialize Alipay service")
	}

	// PaymentService 是核心业务层
	paymentSvc := service.NewPaymentService(repo, alipaySvc, orderClient)

	// 6. 初始化路由并启动 HTTP 服务
	r := router.SetupRouter(paymentSvc)

	log.Printf("[Payment-Service] Server is running on port %s", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
