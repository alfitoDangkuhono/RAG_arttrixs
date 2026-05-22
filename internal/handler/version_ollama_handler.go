package handler

import (
	"AI/internal/ollama"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckOllamaTags(c *gin.Context) {

	answer, err := ollama.CheckTagsOllama()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": answer,
	})
}
