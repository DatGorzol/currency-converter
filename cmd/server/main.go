package main

import (
	"fmt"

	"github.com/DatGorzol/currency-api/internal/handler"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Проверка сервиса
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Курсы валют
	r.GET("/rates", handler.GetRatesHandler())

	// Конвертация
	r.GET("/convert", handler.ConvertHandler())

	// История конвертаций
	r.GET("/history", handler.HistoryHandler())

	fmt.Println("Server running on port 8080")
	r.Run(":8080")
}
