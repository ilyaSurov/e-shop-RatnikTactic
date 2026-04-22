package handler

import (
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductCharacteristicHandler struct {
	service *service.ProductCharacteristicService
}

func NewProductCharacteristicHandler(service *service.ProductCharacteristicService) *ProductCharacteristicHandler {
	return &ProductCharacteristicHandler{service: service}
}

type replaceProductCharacteristicsRequest struct {
	Items []service.ProductCharacteristicUpsert `json:"items" binding:"required"`
}

func (h *ProductCharacteristicHandler) GetByProduct(c *gin.Context) {
	productID, err := parseProductID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	rows, err := h.service.GetByProductID(c, productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, rows)
}

func (h *ProductCharacteristicHandler) ReplaceByProduct(c *gin.Context) {
	productID, err := parseProductID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req replaceProductCharacteristicsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ReplaceByProductID(c, productID, req.Items); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "product characteristics updated"})
}

func parseProductID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 32)
	return uint(id), err
}
