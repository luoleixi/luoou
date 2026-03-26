package main

import (
	"context"
	"log"
	"luoou/infra-client/mq"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
	"luoou/order-service/config"
	"luoou/order-service/internal/client"
	"luoou/order-service/internal/consumer"
	"luoou/order-service/internal/repository"
	"luoou/order-service/internal/service"
	"luoou/order-service/internal/utils"
	"luoou/order-service/router"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func startOrderCompensator(svc *service.OrderService) {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for {
			select {
			case <-ticker.C:
				log.Printf("[Cron] 开始扫描超时订单...")
				svc.CleanTimeOrders(context.Background())
			}
		}
	}()
}

func main() {
	config.Init()
	// 1. 加载配置
	cfg := config.Global
	rdb := redis.NewClient(cfg.Redis)
	db := mysql.NewClient(cfg.Mysql)

	utils.InitIdGenerator(int64(cfg.Server.NodeId))

	producer, err := mq.NewProducer(cfg.Kafka)
	if err != nil {
		log.Fatalf("Cannot create producer: %s", err)
	}
	defer producer.Close()

	orderConsumer, err := mq.NewConsumer(cfg.Kafka, cfg.Seckill.OrderGroup)
	if err != nil {
		log.Fatalf("Failed to create consumer: %v", err)
	}
	defer orderConsumer.Close()

	repo := repository.NewOrderRepository(db, rdb)
	productClient := client.NewProductClient()
	svc := service.NewOrderService(repo, producer, &cfg.Seckill, productClient)
	startOrderCompensator(svc)

	consumerHandler := consumer.NewSeckillOrderConsumer(repo, producer, &cfg.Seckill)
	orderConsumer.Start(context.Background(), []string{cfg.Seckill.OrderTopic}, consumerHandler)

	setuprouter := router.SetupRouter(svc)
	port := cfg.Server.Port
	srv := &http.Server{
		Addr:    port,
		Handler: setuprouter,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
}
