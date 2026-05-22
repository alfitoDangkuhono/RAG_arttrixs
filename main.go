package main

import (
	"AI/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.POST("/chat", handler.ChatHandler)
	router.GET("/ollama-tags", handler.CheckOllamaTags)

	router.Run(":9090")
}
