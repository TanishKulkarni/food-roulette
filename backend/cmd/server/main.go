package main

import (
	"context"
	_ "embed"
	"log"
	"os"

	"github.com/TanishKulkarni/food-roulette/backend/internal/config"
	"github.com/TanishKulkarni/food-roulette/backend/internal/db"
	"github.com/TanishKulkarni/food-roulette/backend/internal/router"
)

//go:embed schema.sql
var schema string

func main() {
	cfg := config.Load()

	// Render (and other hosts) pass settings as env vars; these override config when set.
	if v := os.Getenv("PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	// create tables if they don't exist yet
	if _, err := pool.Exec(context.Background(), schema); err != nil {
		log.Fatalf("schema: %v", err)
	}

	log.Printf("listening on :%s", cfg.Port)
	if err := router.New(pool, cfg.JWTSecret).Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
