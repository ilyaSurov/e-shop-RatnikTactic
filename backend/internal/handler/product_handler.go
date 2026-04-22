// internal/handler/product_handler.go
package handler

import (
	"backend/internal/model"
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService   *service.ProductService
	brandService     *service.BrandService
	categoryService  *service.CategoryService
}

func NewProductHandler(productService *service.ProductService, brandService *service.BrandService, categoryService *service.CategoryService) *ProductHandler {
	return &ProductHandler{
		productService:  productService,
		brandService:    brandService,
		categoryService: categoryService,
	}
}

// request structs для Create / Update

type createProductRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description,omitempty"`
	Article     string  `json:"article" binding:"required"`
	SKU         string  `json:"sku" binding:"required"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	CategoryID  uint    `json:"category_id" binding:"required"`
	BrandID     uint    `json:"brand_id" binding:"required"`
	SrcMainImg  string  `json:"src_main_img,omitempty"`
	Stock       uint    `json:"stock" binding:"required"`
}

type updateProductRequest struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Stock       *uint    `json:"stock,omitempty"`
	CategoryID  *uint    `json:"category_id,omitempty"`
	BrandID     *uint    `json:"brand_id,omitempty"`
	SrcMainImg  *string  `json:"src_main_img,omitempty"`
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req createProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := h.brandService.GetBrandByID(c, req.BrandID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand_id"})
		return
	}

	product := &model.Product{
		Title:       req.Title,
		Description: req.Description,
		Article:     req.Article,
		SKU:         req.SKU,
		Price:       req.Price,
		CategoryID:  req.CategoryID,
		BrandID:     req.BrandID,
		SrcMainImg:  req.SrcMainImg,
		Stock:       req.Stock,
		// TimestampCreate установит GORM при создании
	}

	if err := h.productService.CreateProduct(c, product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req updateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.productService.GetProductByID(c, uint(productID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	if req.Title != nil {
		product.Title = *req.Title
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.CategoryID != nil {
		product.CategoryID = *req.CategoryID
	}
	if req.BrandID != nil {
		if _, err := h.brandService.GetBrandByID(c, *req.BrandID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand_id"})
			return
		}
		product.BrandID = *req.BrandID
	}
	if req.SrcMainImg != nil {
		product.SrcMainImg = *req.SrcMainImg
	}

	if err := h.productService.UpdateProduct(c, product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	if err := h.productService.DeleteProduct(c, uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product deleted"})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	productIDStr := c.Param("id")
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

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	search := c.Query("q")
	sort := c.Query("sort")

	var categoryIDs []uint
	if slug := c.Query("category"); slug != "" {
		cat, err := h.categoryService.GetCategoryBySlug(c.Request.Context(), slug)
		if err != nil {
			c.JSON(http.StatusOK, []model.Product{})
			return
		}
		ids, err := h.categoryService.ListSubtreeCategoryIDs(c.Request.Context(), cat.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		categoryIDs = ids
	}

	products, err := h.productService.ListProducts(c, service.ProductListParams{
		Limit:       limit,
		Offset:      offset,
		CategoryIDs: categoryIDs,
		Search:      search,
		Sort:        sort,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, products)
}
