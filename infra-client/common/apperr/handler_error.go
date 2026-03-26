package apperr

import (
	"errors"
	"github.com/gin-gonic/gin"
	"log"
)

func HandlerError(c *gin.Context, err error) {
	var myErr *MyError
	httpStatus := myErr.HTTPCode.HTTPStatus
	if !errors.As(err, &myErr) {
		log.Printf("Unwrapped internal server error: %v", err)
		c.JSON(httpStatus, gin.H{
			"error": "服务器发生错误",
		})
		return
	}

	log.Printf("Internal server error: %v", err)
	c.JSON(httpStatus, gin.H{
		"error": "发生未知错误",
	})
}
