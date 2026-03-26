package router

import (
	"github.com/gin-gonic/gin"
	"luoou/promo-service/internal/handler"
	"luoou/promo-service/internal/service"
)

func SetupRouter(svc *service.PromoService, adminSvc *service.AdminService) *gin.Engine {
	router := gin.Default()
	h := handler.NewPromoHandler(svc)
	adminH := handler.NewAdminHandler(adminSvc)

	_ = h
	_ = adminH

	promoGroup := router.Group("/api/v1/promo")
	{
		promoGroup.GET("/:promoId/url")
		promoGroup.GET("/:promoId/status")
	}

	adminGroup := router.Group("/api/v1/admin/promo")
	{
		adminGroup.POST("")
		adminGroup.PUT("/:promoId")
		adminGroup.POST("/:promoId/publish")
		adminGroup.POST("/:promoId/offline")
	}

	return router
}
