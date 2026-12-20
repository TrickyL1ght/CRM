package handlers

import (
	"CRM/internal/model"
	"fmt"

	"github.com/gin-gonic/gin"
)

func (h *Handlers) GetSalesList(c *gin.Context) {
	salesList, err := h.service.GetSalesList()
	if err != nil {
		c.JSON(500, err)
	}

	c.JSON(200, salesList)
}

func (h *Handlers) CreateOrder(c *gin.Context) {
	var request model.CreateOrderRequest
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, map[string]string{"error": "Некорректное тело запроса"})
		return
	}

	if err := h.service.CreateOrder(request); err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Ошибка при сохранении продажи: %s", err.Error())})
		return
	}

	c.JSON(200, gin.H{})
}

func (h *Handlers) GetOrdersList(c *gin.Context) {
	ordersList, err := h.service.GetOrdersList()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Произошла ошибка при получении списка заказов"})
		return
	}
	c.JSON(200, ordersList)
}
