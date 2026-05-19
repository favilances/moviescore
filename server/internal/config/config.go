package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration sourced from environment variables.
type Config struct {
	MongoURI     string
	MongoDBName  string
	JWTSecret    string
	TmdbAPIKey   string
	ServerPort   string
	ClientOrigin string
}

// LoadConfig reads configuration from the environment and .env file if present.
func LoadConfig() Config {
	_ = godotenv.Load()

	cfg := Config{
		MongoURI:     getEnv("MONGODB_URI", "mongodb://127.0.0.1:27017"),
		MongoDBName:  getEnv("MONGODB_DATABASE", "cinetrack"),
		JWTSecret:    getEnv("JWT_SECRET", "changeme"),
		TmdbAPIKey:   getEnv("TMDB_API_KEY", ""),
		ServerPort:   getEnv("PORT", "8080"),
		ClientOrigin: getEnv("CLIENT_ORIGIN", "http://localhost:5173"),
	}

	if cfg.JWTSecret == "changeme" {
		log.Println("warning: using default JWT secret, set JWT_SECRET env var in production")
	}

	if cfg.TmdbAPIKey == "" {
		log.Println("warning: TMDB_API_KEY not set; movie metadata requests will fail")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
