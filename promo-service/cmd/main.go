package main

import (
	"context"
	"log"
	"luoou/infra-client/mysql"
	"luoou/infra-client/redis"
	"luoou/promo-service/config"
	"luoou/promo-service/internal/repository"
	"luoou/promo-service/internal/service"
	"luoou/promo-service/router"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	config.Init()
	cfg := config.Global
	rdb := redis.NewClient(cfg.Redis)
	db := mysql.NewClient(cfg.Mysql)

	repo := repository.NewPromoRepository(db, rdb)
	adminRepo := repository.NewAdminRepository(db, rdb)

	svc := service.NewPromoService(repo, &cfg.Seckill)
	adminSvc := service.NewAdminService(adminRepo, &cfg.Seckill)

	setuprouter := router.SetupRouter(svc, adminSvc)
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
