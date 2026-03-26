package router

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/middleware"
	"luoou/order-service/internal/handler"
	"luoou/order-service/internal/service"
)

func SetupRouter(svc *service.OrderService) *gin.Engine {
	router := gin.Default()
	h := handler.NewOrderHandler(svc)
	api := router.Group("/api/v1")
	{
		orderAuth := api.Group("/orders")
		orderAuth.Use(middleware.AuthMiddleware())
		{
			orderAuth.POST("", h.CreateOrder)
			orderAuth.POST("/create/sec-kill", h.PostSeckillOrder)
			orderAuth.GET("/:orderSn")
			orderAuth.POST("/:orderSn/cancel", h.CancelOrder)
		}
		orderPublic := api.Group("/orders")
		{
			orderPublic.PUT("/:orderSn/status")
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware())
		{
			users.GET("/:userId/orders")
		}
	}
	return router
}
