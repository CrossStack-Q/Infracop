package db

import (
	"context"
	"fmt"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var Pg *pgxpool.Pool

func Connect() {
	cfg := config.C

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)

	if err != nil {
		logger.Log.Fatal("Failed to connect to PostgreSQL", zap.Error(err))
	}

	if err := pool.Ping(ctx); err != nil {
		logger.Log.Fatal("PostgreSQL not responding", zap.Error(err))
	}

	Pg = pool

	logger.Log.Info("Connected to PostgreSQL")
}
