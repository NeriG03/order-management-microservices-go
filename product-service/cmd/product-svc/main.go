package main

import (
	"log"

	"github.com/NeriG03/product-service/internal/app"
	"github.com/NeriG03/product-service/internal/config"
)

func main() {
	cfg := config.Envs
	_, err := app.NewApp(cfg)
	if err != nil {
		log.Fatalf("Error al iniciar la aplicación: %v", err)
	}
}
