package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

var Envs = loadEnvs()

type Config struct {
	DBHost    string
	DBPort    string
	DBName    string
	DBUser    string
	DBPssword string
	DBURL     string
	AppPort   string
	SSLMode   string
}

func loadEnvs() *Config {
	_ = godotenv.Load()

	return &Config{
		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    getEnv("DB_PORT", "5432"),
		DBName:    getEnv("DB_NAME", "api_db"),
		DBUser:    getEnv("DB_USER", "neri_api_user"),
		DBPssword: getEnv("DB_PASSWORD", "neri_api_password"),
		AppPort:   getEnv("PORT", "8080"),
		SSLMode:   getEnv("SSL_MODE", "disable"),
		DBURL: getEnv("DB_URL",
			fmt.Sprintf("postgresql://%s:%s@%s:%s/%s", getEnv("DB_USER", "neri_api_user"), getEnv("DB_PASSWORD", "neri_api_password"), getEnv("DB_HOST", "localhost"), getEnv("DB_PORT", "5432"), getEnv("DB_NAME", "api_db"))),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}