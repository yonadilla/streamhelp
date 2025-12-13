package main

import (
	"log"
	"streamHelper_backend/internal/api"
	"streamHelper_backend/internal/config"
	"streamHelper_backend/internal/db"

	"github.com/joho/godotenv"
)

	

func main() {
	cfg := config.LoadConfig()
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Config not loaded in db, %v", err)
	}
	pool, err := db.NewPostgreSQLStorage(cfg)
	if err != nil {
        log.Fatalf("DB connection failed: %v", err)
    }
	defer pool.Close()

	server := api.NewAPIServer(":8080", pool)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}