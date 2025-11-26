package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/server"
	"github.com/CrossStack-Q/InfraCop/backend/internal/tools"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type MultiExecutor struct {
	Docker tools.Executor
	K8s    tools.Executor
	Git    tools.Executor
}

func (m *MultiExecutor) ExecuteStep(ctx context.Context, step tools.Step) (tools.StepResult, error) {
	switch {
	case step.Type == "docker.list" || step.Type == "docker.restart":
		return m.Docker.ExecuteStep(ctx, step)
	case step.Type == "k8s.pods":
		return m.K8s.ExecuteStep(ctx, step)
	case step.Type == "git.commit":
		return m.Git.ExecuteStep(ctx, step)
	default:
		return tools.StepResult{Ok: false, Error: "unknown step"}, nil
	}
}

func main() {
	config.Load()
	logger.Init(config.C.AppEnv)
	db.Connect()

	if config.C.AppEnv == "dev" {
		_ = db.RunMigrations()
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	userStore := db.NewUserStore(db.Pg)
	workflowStore := db.NewWorkflowStore(db.Pg)
	runStore := db.NewRunStore(db.Pg)
	ragStore := db.NewRAGStore(db.Pg)

	dockerExec, _ := tools.NewDockerExecutor()
	k8sExec, _ := tools.NewK8sExecutor("~/.kube/config")
	gitExec := tools.NewGitExecutor()

	exec := &MultiExecutor{
		Docker: dockerExec,
		K8s:    k8sExec,
		Git:    gitExec,
	}

	promURL := "http://localhost:9090"

	r := server.SetupRouter(
		userStore,
		workflowStore,
		runStore,
		ragStore,
		redisClient,
		exec,
		promURL,
	)

	addr := fmt.Sprintf(":%s", config.C.AppPort)
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("server error", zap.Error(err))
		}
	}()

	logger.Log.Info("server running", zap.String("port", config.C.AppPort))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = srv.Shutdown(ctx)
	logger.Log.Info("server stopped")
}
