package worker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/tools"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Worker struct {
	Redis        *redis.Client
	RunStore     *db.RunStore
	Exec         tools.Executor
	QName        string
	PollInterval time.Duration
}

func NewWorker(r *redis.Client, rs *db.RunStore, exec tools.Executor) *Worker {
	return &Worker{Redis: r, RunStore: rs, Exec: exec, QName: "runs:queue", PollInterval: 2 * time.Second}
}

func (w *Worker) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			res, err := w.Redis.BLPop(ctx, 5*time.Second, w.QName).Result()
			if err != nil {
				time.Sleep(w.PollInterval)
				continue
			}
			if len(res) < 2 {
				continue
			}
			runIDStr := res[1]
			runID, err := uuid.Parse(runIDStr)
			if err != nil {
				logger.Log.Error("invalid run id", zap.String("id", runIDStr), zap.Error(err))
				continue
			}
			go w.handleRun(ctx, runID)
		}
	}
}

func (w *Worker) handleRun(ctx context.Context, runID uuid.UUID) {
	ctx = context.Background()
	if err := w.RunStore.UpdateStatus(ctx, runID, "running"); err != nil {
		logger.Log.Error("update running failed", zap.Error(err))
	}
	run, err := w.RunStore.Get(ctx, runID)
	if err != nil {
		logger.Log.Error("fetch run failed", zap.String("run", runID.String()), zap.Error(err))
		_ = w.RunStore.UpdateStatus(ctx, runID, "failed")
		return
	}
	var steps []tools.Step
	if len(run.Input) > 0 {
		_ = json.Unmarshal(run.Input, &steps)
	}
	var overallSuccess = true
	for _, step := range steps {
		res, err := w.Exec.ExecuteStep(ctx, step)
		outb, _ := json.Marshal(res)
		_ = w.RunStore.AddLog(ctx, runID, "info", "step_executed", outb)
		_ = w.RunStore.AppendOutput(ctx, runID, outb)
		if err != nil || !res.Ok {
			overallSuccess = false
			break
		}
	}
	if overallSuccess {
		_ = w.RunStore.UpdateStatus(ctx, runID, "success")
	} else {
		_ = w.RunStore.UpdateStatus(ctx, runID, "failed")
	}
}
