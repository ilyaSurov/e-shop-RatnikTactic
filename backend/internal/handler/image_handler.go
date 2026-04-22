// internal/handler/image_handler.go
package handler

import (
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ImageHandler struct {
	imageService   *service.ImageService
	productService *service.ProductService
}

func NewImageHandler(imageService *service.ImageService, productService *service.ProductService) *ImageHandler {
	return &ImageHandler{imageService: imageService, productService: productService}
}

func (h *ImageHandler) UploadImage(c *gin.Context) {
	productIDStr := c.Param("product_id")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	file, handler, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image file required"})
		return
	}
	defer file.Close()

	src, err := h.imageService.UploadImage(c, uint(productID), file, handler.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload image"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"src": src})
}

func (h *ImageHandler) GetImagesByProduct(c *gin.Context) {
	productIDStr := c.Param("product_id")
	if productIDStr == "" {
		productIDStr = c.Param("id")
	}
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	product, err := h.productService.GetProductByID(c, uint(productID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	images, err := h.imageService.GetGalleryImagesByProductID(c, uint(productID), product.SrcMainImg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, images)
}

func (h *ImageHandler) DeleteImage(c *gin.Context) {
	imageIDStr := c.Param("id")
	imageID, err := strconv.ParseUint(imageIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid image id"})
		return
	}

	if err := h.imageService.DeleteImage(c, uint(imageID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "image deleted"})
}
