package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/DatGorzol/currency-api/internal/model"
	"github.com/DatGorzol/currency-api/internal/service"
	"github.com/gin-gonic/gin"
)

func ConvertHandler() gin.HandlerFunc {
	return func(c *gin.Context) {

		from := c.DefaultQuery("from", "USD")
		to := c.DefaultQuery("to", "EUR")
		amountStr := c.DefaultQuery("amount", "1")

		amount, err := strconv.ParseFloat(amountStr, 64)
		if err != nil || amount <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid amount"})
			return
		}

		result, err := service.ConvertCurrency(from, to, amount)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Сохраняем в историю
		service.AddToHistory(model.ConversionRecord{
			From:      from,
			To:        to,
			Amount:    amount,
			Result:    result,
			Timestamp: time.Now(),
		})

		c.JSON(http.StatusOK, gin.H{
			"from":   from,
			"to":     to,
			"amount": amount,
			"result": result,
		})
	}
}
