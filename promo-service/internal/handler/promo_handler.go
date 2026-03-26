package handler

import (
	"luoou/promo-service/internal/service"
)

type PromoHandler struct {
	svc *service.PromoService
}

type AdminHandler struct {
	svc *service.AdminService
}

func NewPromoHandler(svc *service.PromoService) *PromoHandler {
	return &PromoHandler{svc: svc}
}
func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}
