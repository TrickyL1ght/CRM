package handlers

import (
	"CRM/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handlers) CreateLivestockType(c *gin.Context) {
	var request model.LivestockType
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "Некорректное тело запроса"})
		return
	}

	err := h.service.CreateLivestockType(request)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Возникла ошибка при сохранении типа сырья"})
		return
	}

	c.JSON(200, gin.H{"message": "Тип сырья успешно сохранен"})
}

func (h *Handlers) UpdateLivestockType(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Некорректный id"})
		return
	}

	var request model.LivestockType
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "Некорректное тело запроса"})
		return
	}

	request.Id = id

	err = h.service.UpdateLivestockType(request)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Возникла ошибка при обновлении данных"})
		return
	}

	c.JSON(200, gin.H{"message": "Тип сырья успешно обновлен"})
}

func (h *Handlers) DeleteLivestockType(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Некорректный id"})
		return
	}

	err = h.service.DeleteLivestockType(id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "message": "Возникла ошибка при удалении данных"})
		return
	}

	c.JSON(200, gin.H{"message": "Тип сырья успешно удален"})
}
