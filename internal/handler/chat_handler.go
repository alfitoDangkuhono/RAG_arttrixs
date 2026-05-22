package handler

import (
	"AI/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChatRequest struct {
	Question string `json:"question"`
}

func ChatHandler(c *gin.Context) {

	var request ChatRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	if request.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "question is required",
		})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Status(http.StatusOK)

	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	err := service.AskAIStream(request.Question, c.Writer)
	if err != nil {
		fmt.Println("stream error:", err)
	}
}
