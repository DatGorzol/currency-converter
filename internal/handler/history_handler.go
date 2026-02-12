package handler

import (
	"net/http"

	"github.com/DatGorzol/currency-api/internal/service"
	"github.com/gin-gonic/gin"
)

func HistoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		history := service.GetHistory()
		c.JSON(http.StatusOK, history)
	}
}
