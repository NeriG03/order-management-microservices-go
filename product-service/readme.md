# Product Service

Microservicio de productos para el sistema de gestión de pedidos.

## Requisitos del Sistema

- **Go** 1.25.5+
- **Docker** y **Docker Compose**
- **PostgreSQL** 15+
- **golang-migrate** (para migraciones de base de datos)

## Dependencias del Proyecto

### Dependencias Principales

| Dependencia | Versión | Descripción |
|-------------|---------|-------------|
| [gin-gonic/gin](https://github.com/gin-gonic/gin) | v1.11.0 | Framework HTTP de alto rendimiento |
| [go-playground/validator](https://github.com/go-playground/validator) | v10.28.0 | Validación de structs y campos |
| [jackc/pgx](https://github.com/jackc/pgx) | v5.7.6 | Driver PostgreSQL nativo para Go |
| [joho/godotenv](https://github.com/joho/godotenv) | v1.5.1 | Carga de variables de entorno desde `.env` |

### Instalación de Dependencias

```bash
# Instalar todas las dependencias
go mod download

# O usar go mod tidy para sincronizar
go mod tidy
```

### Instalación Individual

```bash
# Gin - Framework HTTP
go get -u github.com/gin-gonic/gin

# Validator - Validación de datos
go get -u github.com/go-playground/validator/v10

# PGX - Driver PostgreSQL
go get -u github.com/jackc/pgx/v5

# Godotenv - Variables de entorno
go get -u github.com/joho/godotenv
```

## Herramientas de Desarrollo

### golang-migrate

Herramienta para gestionar migraciones de base de datos.

```bash
# Instalación en Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# O con Go
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

## Configuración

### Variables de Entorno

Crea un archivo `.env` en la raíz del proyecto:

```env
# Base de datos
DB_HOST=localhost
DB_PORT=5432
DB_NAME=api_db
DB_USER=neri_api_user
DB_PASSWORD=neri_api_password
SSL_MODE=disable

# Aplicación
PORT=8080
```

## Comandos del Makefile

```bash
# Compilar el proyecto
make build

# Compilar para producción (optimizado)
make build-prod

# Ejecutar el servicio
make run

# Ejecutar en modo producción
make run-prod

# Migraciones
make migrate-create name=nombre_migracion  # Crear nueva migración
make migrate-up                             # Aplicar migraciones
make migrate-down                           # Revertir última migración
make migrate-force version=X                # Forzar versión de migración
```

## Estructura del Proyecto

```
product-service/
├── cmd/
│   └── product-svc/
│       └── main.go              # Punto de entrada
├── internal/
│   ├── app/
│   │   └── app.go               # Inicialización de la aplicación
│   ├── config/
│   │   └── config.go            # Configuración y variables de entorno
│   ├── domain/
│   │   └── service/             # Lógica de negocio
│   └── infrastructure/
│       ├── http/                # Handlers y rutas HTTP
│       └── persistence/         # Repositorios y acceso a datos
├── db/
│   └── migrations/              # Archivos de migración SQL
├── proto/
│   └── product.proto            # Definiciones Protocol Buffers
├── .env                         # Variables de entorno (no commitear)
├── go.mod                       # Dependencias del módulo
├── go.sum                       # Checksums de dependencias
└── makefile                     # Comandos de automatización
```

## Endpoints

| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/health` | Health check del servicio |
| GET | `/api/v1/products` | Listar productos |
| GET | `/api/v1/categories` | Listar categorías |

## Ejecución

```bash
# 1. Clonar el repositorio
git clone https://github.com/NeriG03/product-service.git
cd product-service

# 2. Configurar variables de entorno
cp .env.example .env
# Editar .env con tus valores

# 3. Instalar dependencias
go mod tidy

# 4. Ejecutar migraciones
make migrate-up

# 5. Iniciar el servicio
make run
```

El servicio estará disponible en `http://localhost:8080`