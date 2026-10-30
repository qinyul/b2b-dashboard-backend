package db

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	Pool *pgxpool.Pool
	once sync.Once
)

// GetPool returns a singleton database connection pool
func GetPool() *pgxpool.Pool {
	once.Do(func() {
		dbURL := os.Getenv("DATABASE_URL")
		if dbURL == "" {
			panic("DATABASE_URL environment variable is not set")
		}

		config, err := pgxpool.ParseConfig(dbURL)
		if err != nil {
			panic(fmt.Sprintf("Unable to parse DATABASE_URL: %v", err))
		}

		// Serverless optimized pool settings
		config.MaxConns = 5
		config.MinConns = 0
		config.MaxConnLifetime = time.Minute * 10
		config.MaxConnIdleTime = time.Minute * 2

		pool, err := pgxpool.NewWithConfig(context.Background(), config)
		if err != nil {
			panic(fmt.Sprintf("Unable to connect to database: %v", err))
		}

		Pool = pool
	})
	return Pool
}

// ResetPoolForTest closes the existing pool and resets the singleton
// so subsequent tests can initialize a new pool with a new connection string.
func ResetPoolForTest() {
	if Pool != nil {
		Pool.Close()
		Pool = nil
	}
	once = sync.Once{}
}
