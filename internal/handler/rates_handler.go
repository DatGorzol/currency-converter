package handler

import (
	"net/http"

	"github.com/DatGorzol/currency-api/internal/service"
	"github.com/gin-gonic/gin"
)

func GetRatesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {

		base := c.DefaultQuery("base", "USD")

		rates, err := service.GetLatestRates(base)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, rates)
	}
}
