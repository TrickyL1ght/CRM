package handlers

import (
	"CRM/internal/model"

	"github.com/gin-gonic/gin"
)

func (h *Handlers) GetOffalList(c *gin.Context) {
	offalList, err := h.service.GetOffalList()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, offalList)
}

func (h *Handlers) UpdateOffal(c *gin.Context) {
	var request model.Offal
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "message": "Ошибка при распознавании тела запроса"})
		return
	}

	err = h.service.UpdateOffal(request)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Ошибка при изменении данных субпродукта"})
		return
	}

	c.JSON(200, gin.H{"message": "Данные успешно изменены"})
}
