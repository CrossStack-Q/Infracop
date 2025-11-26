package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/auth"
	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/server"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	// Load config
	config.Load()

	logger.Init(config.C.AppEnv)

	auth.InitJWT()

	db.Connect()

	if config.C.AppEnv == "dev" {
		if err := db.RunMigrations(); err != nil {
			logger.Log.Error("failed running migrations", zap.Error(err))
		}
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	userStore := db.NewUserStore(db.Pg)
	workflowStore := db.NewWorkflowStore(db.Pg)
	runStore := db.NewRunStore(db.Pg)

	r := server.SetupRouter(userStore, workflowStore, runStore, redisClient)

	addr := fmt.Sprintf(":%s", config.C.AppPort)
	logger.Log.Info("🚀 InfraCopilot backend is running", zap.String("port", config.C.AppPort))

	// start server in a goroutine
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("server failed", zap.Error(err))
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("server forced to shutdown", zap.Error(err))
	}
	logger.Log.Info("server exited cleanly")
}
