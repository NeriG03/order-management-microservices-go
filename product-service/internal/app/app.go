package app

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/NeriG03/product-service/internal/config"
	"github.com/NeriG03/product-service/internal/infrastructure/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type App struct {
	cfg *config.Config
	db  *sql.DB
}

func NewApp(cfg *config.Config) (*App, error) {
	db, err := setUpDatabase(cfg)
	if err != nil {
		return nil, err
	}

	app := &App{cfg: cfg, db: db}

	server := http.NewServer(db)
	if err := server.Start(cfg.AppPort); err != nil {
		return nil, fmt.Errorf("error al iniciar el servidor: %w", err)
	}

	return app, nil
}

func setUpDatabase(cfg *config.Config) (*sql.DB, error) {
	dsn := cfg.DBURL
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, errors.New("unable to connect to database: " + err.Error())
	}
	fmt.Println("Successfully connected to the database")
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(time.Hour)

	return db, nil
}
