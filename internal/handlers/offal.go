package handlers

import (
	"CRM/internal/model"
	"strconv"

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

func (h *Handlers) CreateOffal(c *gin.Context) {
	var request model.Offal
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "message": "Некорректное тело запроса"})
		return
	}

	err := h.service.CreateOffal(request)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Возникала ошибка при сохранении субпродукта"})
		return
	}

	c.JSON(200, gin.H{"message": "Субпродукт успешно сохранен"})
}

func (h *Handlers) DeleteOffal(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "message": "Передан некорректный id"})
		return
	}

	err = h.service.DeleteOffal(id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Возникла ошибка при удалении субпродукта"})
		return
	}

	c.JSON(200, gin.H{"message": "Субпродукт успешно удален"})
}
