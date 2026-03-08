package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Database       DatabaseConfig
	Server         ServerConfig
	JWTSecret      string
	Env            string
	AllowedOrigins []string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type ServerConfig struct {
	Port string
	// Rate limiting (token bucket per IP)
	RateLimitRequests int           // tokens per window
	RateLimitWindow   time.Duration // refill interval
}

// Global config instance
var config *Config

func LoadConfig() (*Config, error) {

	godotenv.Load()

	config := &Config{
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "blog"),
		},
		Server: ServerConfig{
			Port:              getEnv("SERVER_PORT", "8080"),
			RateLimitRequests: getEnvAsInt("RATE_LIMIT_REQUESTS", 10),
			RateLimitWindow:   time.Duration(getEnvAsInt("RATE_LIMIT_WINDOW_SECONDS", 60)) * time.Second,
		},
		JWTSecret: getEnv("JWT_SECRET", ""),
		AllowedOrigins: []string{
			getEnv("ALLOWED_ORIGIN", "http://localhost:3000"),
			getEnv("ALLOWED_ORIGIN_2", "http://localhost:5173"),
		},
	}

	return config, nil
}

func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func getEnvAsInt(name string, defaultVal int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}

func GetConfig() *Config {
	if config != nil {
		return config
	}

	config, err := LoadConfig()

	if err != nil {
		panic("failed to load config" + err.Error())
	}

	return config
}
