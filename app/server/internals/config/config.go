package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	JWTExpiryHours int
	CORSOrigin     string
	MigrationsDir  string
}

func LoadConfig() (*Config, error) {
	// Try loading from .env in current dir, then ../.env
	if err := godotenv.Load(".env"); err != nil {
		if err := godotenv.Load("../.env"); err != nil {
			log.Println("No .env file found, using system environment variables")
		}
	}

	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "")
	if dbURL == "" {
		// Fallback to Supabase connection string from app/.env if set
		dbURL = getEnv("SUPABASE_CONNECTION_STRING", "")
	}

	jwtSecret := getEnv("JWT_SECRET", "hellodev_default_jwt_secret_key_change_in_prod_12345")

	expiryHoursStr := getEnv("JWT_EXPIRY_HOURS", "72")
	expiryHours, err := strconv.Atoi(expiryHoursStr)
	if err != nil {
		expiryHours = 72
	}

	corsOrigin := getEnv("CORS_ORIGIN", "*")
	migrationsDir := getEnv("MIGRATIONS_DIR", "migrations")

	return &Config{
		Port:           port,
		DatabaseURL:    dbURL,
		JWTSecret:      jwtSecret,
		JWTExpiryHours: expiryHours,
		CORSOrigin:     corsOrigin,
		MigrationsDir:  migrationsDir,
	}, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
