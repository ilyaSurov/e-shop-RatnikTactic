package handler

import (
	"backend/internal/service"
	"net/http"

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

	if err := h.characteristicService.CreateCharacteristic(c, req.Title); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "characteristic created"})
}

func (h *CharacteristicHandler) GetCharacteristics(c *gin.Context) {
	characteristics, err := h.characteristicService.GetCharacteristics(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, characteristics)
}
