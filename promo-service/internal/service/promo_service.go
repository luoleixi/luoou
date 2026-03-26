package service

import (
	"luoou/promo-service/config"
	"luoou/promo-service/internal/repository"
)

type PromoService struct {
	repo    *repository.PromoRepository
	seckill *config.Seckill
}

type AdminService struct {
	repo    *repository.AdminRepository
	seckill *config.Seckill
}

func NewPromoService(repo *repository.PromoRepository, sec *config.Seckill) *PromoService {
	return &PromoService{repo, sec}
}

func NewAdminService(repo *repository.AdminRepository, sec *config.Seckill) *AdminService {
	return &AdminService{repo, sec}
}
