package main

import (
	"log"

	"github.com/TanishKulkarni/food-roulette/backend/internal/config"
	"github.com/TanishKulkarni/food-roulette/backend/internal/db"
	"github.com/TanishKulkarni/food-roulette/backend/internal/router"
)

func main() {
	cfg := config.Load()
	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	log.Printf("listening on :%s", cfg.Port)
	if err := router.New(pool, cfg.JWTSecret).Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
