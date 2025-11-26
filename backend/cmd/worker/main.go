package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/tools"
	"github.com/CrossStack-Q/InfraCop/backend/internal/worker"
	"github.com/redis/go-redis/v9"
)

type NoopExecutor struct{}

func (NoopExecutor) ExecuteStep(ctx context.Context, step tools.Step) (tools.StepResult, error) {
	out, _ := json.Marshal(map[string]any{"step": step})
	return tools.StepResult{Ok: true, Output: out}, nil
}

func main() {
	config.Load()
	logger.Init(config.C.AppEnv)
	db.Connect()
	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	runStore := db.NewRunStore(db.Pg)
	exec := NoopExecutor{}
	w := worker.NewWorker(redisClient, runStore, exec)
	ctx, cancel := context.WithCancel(context.Background())
	go w.Start(ctx)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	cancel()
	time.Sleep(1 * time.Second)
}
