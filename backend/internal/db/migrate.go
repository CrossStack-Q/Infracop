package db

import (
	"context"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func RunMigrations() error {
	cfg := config.C
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	migrationsDir := "scripts/migrations"
	files, err := filepath.Glob(migrationsDir + "/*.sql")
	if err != nil {
		return err
	}

	for _, f := range files {
		logger.Log.Info("Running migration", zap.String("file", f))
		b, err := ioutil.ReadFile(f)
		if err != nil {
			return err
		}
		_, err = conn.Exec(ctx, string(b))
		if err != nil {
			return err
		}
	}

	return nil
}
