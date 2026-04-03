package router

import (
	"github.com/gin-gonic/gin"
	"luoou/payment-service/internal/handler"
	"luoou/payment-service/internal/service"
)

func SetupRouter(svc *service.PaymentService) *gin.Engine {
	router := gin.Default()
	h := handler.NewPaymentHandler(svc)

	api := router.Group("/api/v1")
	{
		payment := api.Group("/pay")
		{
			payment.POST("/initiate", h.InitiatePay)
			// payment.POST("/callback/:method", h.HandleCallback) // 假设这些方法在 handler 中
			// payment.GET("/query/:orderSn", h.QueryStatus)
			// payment.POST("/refund/initiate", h.InitiateRefund)
		}
	}

	return router
}
