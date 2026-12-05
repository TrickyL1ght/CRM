package handlers

import (
	"CRM/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h Handlers) CreateSupply(c *gin.Context) {

	var request model.Supply
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, map[string]string{"message": err.Error()})
		return
	}

	err := h.service.CreateSupply(request)
	if err != nil {
		c.JSON(400, map[string]interface{}{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{})
}

func (h Handlers) ListSupplies(c *gin.Context) {
	supplyList, err := h.service.ListSupplies()
	if err != nil {
		c.JSON(400, err)
		return
	}

	c.JSON(200, supplyList)
}

func (h Handlers) GetSupply(c *gin.Context) {
	supplyId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, map[string]string{"message": "incorrect id"})
	}

	supply, err := h.service.GetSupply(supplyId)
	if err != nil {
		c.JSON(400, err)
		return
	}

	reminder, err := h.service.GetReminderById(supplyId)
	if err != nil {
		c.JSON(500, err)
		return
	}

	livestock_type, err := h.service.GetLivestockTypeById(supply.LivestockTypeId)
	if err != nil {
		c.JSON(500, err)
	}

	response := model.SupplyListResponse{
		Id:            supply.Id,
		LivestockType: livestock_type,
		DateOfReceipt: supply.DateOfReceipt,
		CommingFrom:   supply.CommingFrom,
		Weight:        supply.Weight,
		Offals:        supply.Offals,
		Sale:          supply.Sale,
		Remainder:     reminder,
	}
	c.JSON(200, response)
}

func (h Handlers) UpdateSupply(c *gin.Context) {
	var request model.Supply
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{})
		return
	}

	supplyId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, map[string]string{"message": "incorrect id"})
		return
	}

	request.Id = supplyId

	err = h.service.UpdateSupply(request)
	if err != nil {
		c.JSON(400, err)
		return
	}

	c.JSON(200, gin.H{})
}

func (h Handlers) DeleteSupply(c *gin.Context) {
	supplyId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, map[string]string{"message": "incorrect id"})
		return
	}

	err = h.service.DeleteSupply(supplyId)
	if err != nil {
		c.JSON(400, err.Error())
		return
	}

	c.JSON(200, gin.H{})
}
