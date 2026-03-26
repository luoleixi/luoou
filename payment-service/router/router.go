package router

import (
	"github.com/gin-gonic/gin"
	"luoou/payment-service/internal/service"
)

func SetupRouter(svc *service.PaymentService) *gin.Engine {
	router := gin.Default()
	//h := handler.NewPaymentHandler(svc)

	api := router.Group("/api/v1")
	{
		payment := api.Group("/pay")
		{
			payment.POST("/initiate")
			payment.POST("/callback/{method}")
			payment.GET("/query/{orderSn}")
			payment.POST("/refund/initiate")
		}
	}

	return router
}
