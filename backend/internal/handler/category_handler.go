package handler

import (
	"backend/internal/service"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

type createCategoryRequest struct {
	Title          string `json:"title" binding:"required"`
	SrcImg         string `json:"src_img,omitempty"`
	MainCategoryID *uint  `json:"main_category_id,omitempty"`
}

type updateCategoryRequest struct {
	Title          *string `json:"title,omitempty"`
	SrcImg         *string `json:"src_img,omitempty"`
	MainCategoryID *uint   `json:"main_category_id,omitempty"`
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req createCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category, err := h.categoryService.CreateCategory(c, req.Title, req.SrcImg, req.MainCategoryID)
	if err != nil {
		if errors.Is(err, service.ErrCategorySlugTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": "Категория с таким названием уже существует (одинаковый slug в URL). Укажите другое название."})
			return
		}
		if errors.Is(err, service.ErrCategoryEmptySlug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Название не подходит для адреса категории — укажите осмысленное название."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, category)
}

func (h *CategoryHandler) GetCategories(c *gin.Context) {
	categories, err := h.categoryService.GetCategories(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, categories)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	categoryIDStr := c.Param("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	var req updateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category, err := h.categoryService.UpdateCategory(c, uint(categoryID), req.Title, req.SrcImg, req.MainCategoryID)
	if err != nil {
		if errors.Is(err, service.ErrCategorySlugTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": "Категория с таким названием уже существует (одинаковый slug в URL). Укажите другое название."})
			return
		}
		if errors.Is(err, service.ErrCategoryEmptySlug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Название не подходит для адреса категории — укажите осмысленное название."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, category)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	categoryIDStr := c.Param("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	if err := h.categoryService.DeleteCategory(c, uint(categoryID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category deleted"})
}

func (h *CategoryHandler) UploadCategoryImage(c *gin.Context) {
	categoryIDStr := c.Param("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	file, handler, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image file required"})
		return
	}
	defer file.Close()

	category, err := h.categoryService.UploadCategoryImage(c, uint(categoryID), file, handler.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload image"})
		return
	}
	c.JSON(http.StatusOK, category)
}
