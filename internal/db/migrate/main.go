package main

import (
	"fmt"
	"log"
	"os"
	"streamHelper_backend/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg := config.LoadConfig()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
    cfg.DB_USER, cfg.DB_PASS, cfg.DB_HOST, cfg.DB_PORT, cfg.DB_NAME, cfg.DB_SSLMODE,)
	m, _ := migrate.New("file://internal/db/migrate/migrations", dsn)
		
	if len(os.Args) < 2 {
		log.Fatal("please provide a command: up or down")
	}

	cmd := os.Args[1]
		switch cmd {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal("migration Up failed", err)
		}
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal("migration Down failed", err)
		}
	default:
		log.Fatalf("unknown command: %s (expected 'up' or 'down')", cmd)
	}

	fmt.Println("Args:", os.Args)
	fmt.Println("Cmd:", cmd)

    fmt.Println("Migration executed successfully.")
}