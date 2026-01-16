package http

import (
	"net/http"

	"github.com/NeriG03/product-service/internal/domain/dto"
	"github.com/NeriG03/product-service/internal/domain/service"
	"github.com/NeriG03/product-service/pkg"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) RegisterRoutes(router *gin.RouterGroup) {
	productGroup := router.Group("/products")
	{
		productGroup.GET("", h.getAllProducts)
		productGroup.POST("", h.createProduct)
		productGroup.GET("/:id", h.getProductByID)
		productGroup.PUT("/:id", h.updateProduct)
		productGroup.DELETE("/:id", h.deleteProduct)
	}
}

func (h *ProductHandler) getAllProducts(c *gin.Context) {
	products, err := h.service.GetAllProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Products retrieved successfully",
		"data":    products,
	})
}

func (h *ProductHandler) createProduct(c *gin.Context) {
	var product dto.ProductRequest
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, pkg.NewValidationErrorResponse(err))
		return
	}

	createdProduct, err := h.service.CreateProduct(c.Request.Context(), product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product created successfully",
		"data":    createdProduct,
	})
}

func (h *ProductHandler) getProductByID(c *gin.Context) {
	id := c.Param("id")

	product, err := h.service.GetProductByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product retrieved successfully",
		"data":    product,
	})
}

func (h *ProductHandler) updateProduct(c *gin.Context) {
	id := c.Param("id")

	var product dto.ProductUpdateRequest
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, pkg.NewValidationErrorResponse(err))
		return
	}

	updatedProduct, err := h.service.UpdateProduct(c.Request.Context(), id, product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product updated successfully",
		"data":    updatedProduct,
	})
}

func (h *ProductHandler) deleteProduct(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeleteProduct(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product deleted successfully",
	})
}
