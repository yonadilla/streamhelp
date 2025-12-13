package service_test

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"streamHelper_backend/internal/config"
	"streamHelper_backend/internal/db"
	"streamHelper_backend/internal/repository"
	service "streamHelper_backend/internal/service/auth"
	"streamHelper_backend/internal/types"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)


var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
    
    _, b, _, _ := runtime.Caller(0)
    basepath := filepath.Dir(b)

    envPath := filepath.Join(basepath, "../../../.env") 
    
    if err := godotenv.Load(envPath); err != nil {
        log.Printf("Warning: .env file not found at %s", envPath)
    }
    cfg := config.LoadConfig()
    var err error
    testDB, err = db.NewPostgreSQLStorage(cfg)

    if err != nil {
        log.Fatalf("DB connect failed: %v", err)
    }

    code := m.Run()
    testDB.Close()
    os.Exit(code)
}


func clearTable (db *pgxpool.Pool) {
	query := `
		TRUNCATE TABLE users RESTART IDENTITY CASCADE
	`
	_ , err := db.Exec(context.Background(), query)

	if err != nil {
        log.Fatalf("Gagal membersihkan tabel users: %v", err)
    }
}

func TestSaveTokenAndProfile(t *testing.T) {
    
    clearTable(testDB)
    authStore := repository.NewStore(testDB)
    svc := service.NewOath2Service(authStore)
    t.Run("LoginOath", func(t *testing.T) {
            mockUserOath := types.GoogleUserInfo{
            Name: "coba",
            Email: "coba@gmail.com",
    }
    userID, err := svc.LoginWithOath(t.Context(), &mockUserOath )

    if err != nil {
        t.Fatalf("LoginWithOath failed: %v", err)
    }
    if userID == 0 {
        t.Fatalf("Expected valid userID, got 0")
    }
    })

    clearTable(testDB)
}
