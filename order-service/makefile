# Cargar variables de entorno desde .env
include .env
export

# Construir DB_URL desde las variables de entorno
DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(SSL_MODE)

# Crea una nueva migración. Uso: make migrate-create name=nombre_de_la_accion
migrate-create:
	migrate create -ext sql -dir db/migrations -seq $(name)

# Aplica cambios
migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" up

# Revierte el último cambio
migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" down 1

# Si algo falla y la migración queda "sucia" (dirty state), esto lo arregla forzando la versión
migrate-force:
	migrate -path db/migrations -database "$(DB_URL)" force $(version)

build:
	go build -o bin/product-service cmd/product-svc/main.go

build-prod:
	go build -ldflags "-s -w" -o bin/product-service cmd/product-svc/main.go

run:build
	./bin/product-service

run-prod:build-prod
	./bin/product-service

