package middleware

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/utils"
	"strings"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "请求未携带Token"})
			c.Abort() // 拦截请求
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(401, gin.H{"error": "Token格式错误"})
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(401, gin.H{"error": "无效的Token"})
			c.Abort()
			return
		}

		c.Set("uid", claims.UID)
		c.Next()
	}
}
