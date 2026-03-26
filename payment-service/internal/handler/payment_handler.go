package handler

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
	"luoou/payment-service/internal/service"
	"net/http"
)

type PaymentHandler struct {
	svc *service.PaymentService
}

func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		svc: svc,
	}
}

func (h *PaymentHandler) InitiatePay(c *gin.Context) {
	uid := c.GetString("uid")
	var req service.PayInitiateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}

	reps, err := h.svc.InitiatePay(c, &req, uid)
	if err != nil {
		apperr.HandlerError(c, err)
		return
	}
	c.JSON(http.StatusOK, reps)
}
