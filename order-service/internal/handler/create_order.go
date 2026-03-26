package handler

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
	"luoou/order-service/internal/service"
	"net/http"
)

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req service.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderSn, err := h.svc.CreateOrder(c.Request.Context(), &req)

	if err != nil {
		apperr.HandlerError(c, err)
	}

	c.JSON(http.StatusCreated, gin.H{
		"msg": "订单创建成功",
		"data": gin.H{
			"orderSn": orderSn,
		},
	})
}

func (h *OrderHandler) PostSeckillOrder(c *gin.Context) {
	var req service.SeckillOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderSn, err := h.svc.CreateSeckillOrder(c.Request.Context(), &req)
	if err != nil {
		apperr.HandlerError(c, err)
	}
	c.JSON(http.StatusCreated, gin.H{
		"msg": "订单创建成功",
		"data": gin.H{
			"order_sn": orderSn,
		},
	})
}
