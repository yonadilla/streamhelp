package db

import (
	"context"
	"fmt"
	"os"
	"streamHelper_backend/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgreSQLStorage(cfg config.Config) (*pgxpool.Pool, error) {
	cfg = config.LoadConfig()
	dsn := fmt.Sprintf("%s", cfg.DB_ADDRESS)

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Wrong address: %v\n", err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
	}
	
	return  pool, err
}