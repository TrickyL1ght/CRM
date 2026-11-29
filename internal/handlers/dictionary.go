package handlers

import (
	"CRM/internal/model"
	"fmt"

	"github.com/gin-gonic/gin"
)

func (h *Handlers) GetDictionary(c *gin.Context) {
	livestockTypeList, err := h.service.GetLivestockTypeList()
	if err != nil {
		c.JSON(500, gin.H{
			"message": "Ошибка при формировании списка типов сырья",
			"error":   fmt.Sprintf("%v", err),
		})
		return
	}

	offals_list, err := h.service.GetOffalList()
	if err != nil {
		c.JSON(500, gin.H{
			"message": "Ошибка при формировании списка субпродуктов",
			"error":   fmt.Sprintf("%v", err),
		})
		return
	}

	c.JSON(200, model.Dictionary{
		Offals:        offals_list,
		LivestockType: livestockTypeList,
	})
}
