package handler

import (
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CharacteristicHandler struct {
	characteristicService *service.CharacteristicService
}

func NewCharacteristicHandler(characteristicService *service.CharacteristicService) *CharacteristicHandler {
	return &CharacteristicHandler{characteristicService: characteristicService}
}

type createCharacteristicRequest struct {
	Title string `json:"title" binding:"required"`
}

func (h *CharacteristicHandler) CreateCharacteristic(c *gin.Context) {
	var req createCharacteristicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ch, err := h.characteristicService.CreateCharacteristic(c, req.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, ch)
}

func (h *CharacteristicHandler) GetCharacteristics(c *gin.Context) {
	characteristics, err := h.characteristicService.GetCharacteristics(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, characteristics)
}

func (h *CharacteristicHandler) UpdateCharacteristic(c *gin.Context) {
	characteristicIDStr := c.Param("id")
	characteristicID, err := strconv.ParseUint(characteristicIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid characteristic id"})
		return
	}

	var req createCharacteristicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	characteristic, err := h.characteristicService.UpdateCharacteristic(c, uint(characteristicID), req.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, characteristic)
}

func (h *CharacteristicHandler) DeleteCharacteristic(c *gin.Context) {
	characteristicIDStr := c.Param("id")
	characteristicID, err := strconv.ParseUint(characteristicIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid characteristic id"})
		return
	}

	if err := h.characteristicService.DeleteCharacteristic(c, uint(characteristicID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "characteristic deleted"})
}
