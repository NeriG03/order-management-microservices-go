package http

import (
	"database/sql"
	"log"

	"github.com/NeriG03/product-service/internal/domain/service"
	"github.com/NeriG03/product-service/internal/infrastructure/persistence"
	"github.com/gin-gonic/gin"
)

type Server struct {
	DB     *sql.DB
	Router *gin.Engine
}

func NewServer(db *sql.DB) *Server {
	server := &Server{
		DB:     db,
		Router: gin.Default(),
	}
	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	s.Router.Use(gin.Recovery())
	api := s.Router.Group("/api/v1")

	categoryRepo := persistence.NewPostgresCategoryRepository(s.DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := NewCategoryHandler(categoryService)
	categoryHandler.RegisterRoutes(api)

	productRepo := persistence.NewPostgresProductRepository(s.DB)
	productService := service.NewProductService(productRepo)
	productHandler := NewProductHandler(productService)
	productHandler.RegisterRoutes(api)

	s.Router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "OK"})
	})
}

func (s *Server) Start(addr string) error {
	log.Printf("Starting server at %s", addr)
	log.Printf("API started at http://localhost:%s", addr)
	return s.Router.Run(":" + addr)
}
