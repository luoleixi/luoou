package handler

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
	"net/http"
)

func (h *PromoHandler) GetSeckillUrl(c *gin.Context) {
	promoId := c.Param("promoId")
	userId := c.Query("userId")

	if promoId == "" || userId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "promoId and userId can't be empty",
		})
	}

	token, err := h.svc.GenerateSeckillToken(c, userId, promoId)
	if err != nil {
		apperr.HandlerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
