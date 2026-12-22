package configs

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DBConnection() (*pgxpool.Pool, error) {
	url := os.Getenv("DB_URL")
	return pgxpool.New(context.Background(), url)
}
