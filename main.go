package main

import (
	"github.com/gin-gonic/gin"

	_ "rucinema/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title RuCinema API
// @version 1.0
// @description API кинотеатра
// @host localhost:8080
// @BasePath /api
func main() {
	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		// @Summary Ping
		// @Description Проверка сервера
		// @Tags health
		// @Success 200 {object} map[string]string
		// @Router /ping [get]
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})
	}

	r.Run(":8080")
}
