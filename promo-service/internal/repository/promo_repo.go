package repository

import (
	"gorm.io/gorm"
	"luoou/infra-client/redis"
)

type PromoRepository struct {
	db  *gorm.DB
	Rdb *redis.Client
}

type AdminRepository struct {
	db  *gorm.DB
	Rdb *redis.Client
}

func NewPromoRepository(db *gorm.DB, rdb *redis.Client) *PromoRepository {
	return &PromoRepository{
		db:  db,
		Rdb: rdb,
	}
}

func NewAdminRepository(db *gorm.DB, rdb *redis.Client) *AdminRepository {
	return &AdminRepository{
		db:  db,
		Rdb: rdb,
	}
}
