package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	GroqAPIKey  string
}

func Load() Config {
	_ = godotenv.Load()
	c := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		GroqAPIKey:  os.Getenv("GROQ_API_KEY"),
	}
	if c.DatabaseURL == "" || c.JWTSecret == "" {
		log.Fatal("DATABASE_URL and JWT_SECRET are required")
	}
	return c
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
