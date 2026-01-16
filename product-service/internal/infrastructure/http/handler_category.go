package http

import (
	"net/http"
	"strconv"

	"github.com/NeriG03/product-service/internal/domain/dto"
	"github.com/NeriG03/product-service/internal/domain/service"
	"github.com/NeriG03/product-service/pkg"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service service.CategoryService
}

func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) RegisterRoutes(router *gin.RouterGroup) {
	categoryGroup := router.Group("/categories")
	{
		categoryGroup.GET("", h.getAllCategories)
		categoryGroup.POST("", h.createCategory)
		categoryGroup.GET("/:id", h.getCategoryByID)
		categoryGroup.PUT("/:id", h.updateCategory)
		categoryGroup.DELETE("/:id", h.deleteCategory)
	}
}

func (h *CategoryHandler) getAllCategories(c *gin.Context) {
	categories, err := h.service.GetAllCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Categories retrieved successfully",
		"data":    categories,
	})
}

func (h *CategoryHandler) createCategory(c *gin.Context) {
	var category dto.CategoryRequest
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, pkg.NewValidationErrorResponse(err))
		return
	}

	createdCategory, err := h.service.CreateCategory(c.Request.Context(), category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Category created successfully",
		"data":    createdCategory,
	})
}

func (h *CategoryHandler) getCategoryByID(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	category, err := h.service.GetCategoryByID(c.Request.Context(), idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Category retrieved successfully",
		"data":    category,
	})
}

func (h *CategoryHandler) updateCategory(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var category dto.CategoryUpdateRequest
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, pkg.NewValidationErrorResponse(err))
		return
	}

	updatedCategory, err := h.service.UpdateCategory(c.Request.Context(), idInt, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Category updated successfully",
		"data":    updatedCategory,
	})
}

func (h *CategoryHandler) deleteCategory(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = h.service.DeleteCategory(c.Request.Context(), idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Category deleted successfully",
	})
}
