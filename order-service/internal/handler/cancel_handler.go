package handler

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
	"luoou/order-service/internal/service"
	"net/http"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{
		svc: svc,
	}
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderSn := c.Param("orderSn")
	if orderSn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "订单号不能为空"})
		return
	}

	uid := c.GetString("uid")
	err := h.svc.CancelOrder(c, uid, orderSn)
	if err != nil {
		apperr.HandlerError(c, err)
		return
	}
	c.JSON(200, gin.H{"message": "订单已取消"})
}
