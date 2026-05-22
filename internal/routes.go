package internal

import (
	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	api := router.Group("api/v1")

	api.POST("/chat")
}
