package db

import (
	"context"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Run struct {
	ID          uuid.UUID  `json:"id"`
	WorkflowID  *uuid.UUID `json:"workflow_id,omitempty"`
	InitiatorID *uuid.UUID `json:"initiator_id,omitempty"`
	Status      string     `json:"status"`
	Input       []byte     `json:"input"`
	Output      []byte     `json:"output"`
	CreatedAt   time.Time  `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
}

type RunStore struct {
	pool *pgxpool.Pool
}

func NewRunStore(pool *pgxpool.Pool) *RunStore {
	return &RunStore{pool: pool}
}

func (s *RunStore) Create(ctx context.Context, workflowID *uuid.UUID, initiatorID *uuid.UUID, input []byte) (*Run, error) {
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO runs (id, workflow_id, initiator_id, status, input, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, id, workflowID, initiatorID, "pending", input, now)
	if err != nil {
		logger.Log.Error("create run failed", zap.Error(err))
		return nil, err
	}
	return &Run{ID: id, WorkflowID: workflowID, InitiatorID: initiatorID, Status: "pending", Input: input, CreatedAt: now}, nil
}

func (s *RunStore) Get(ctx context.Context, id uuid.UUID) (*Run, error) {
	row := s.pool.QueryRow(ctx, `SELECT id, workflow_id, initiator_id, status, input, output, created_at, started_at, finished_at FROM runs WHERE id = $1`, id)
	var r Run
	var workflowID *uuid.UUID
	var initiatorID *uuid.UUID
	err := row.Scan(&r.ID, &workflowID, &initiatorID, &r.Status, &r.Input, &r.Output, &r.CreatedAt, &r.StartedAt, &r.FinishedAt)
	if err != nil {
		return nil, err
	}
	r.WorkflowID = workflowID
	r.InitiatorID = initiatorID
	return &r, nil
}

func (s *RunStore) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	now := time.Now().UTC()
	if status == "running" {
		_, err := s.pool.Exec(ctx, `UPDATE runs SET status=$1, started_at=$2 WHERE id=$3`, status, now, id)
		return err
	}
	if status == "success" || status == "failed" || status == "cancelled" {
		_, err := s.pool.Exec(ctx, `UPDATE runs SET status=$1, finished_at=$2 WHERE id=$3`, status, now, id)
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE runs SET status=$1 WHERE id=$2`, status, id)
	return err
}

func (s *RunStore) AppendOutput(ctx context.Context, id uuid.UUID, out []byte) error {
	_, err := s.pool.Exec(ctx, `UPDATE runs SET output = COALESCE(output, '[]'::jsonb) || $1 WHERE id = $2`, out, id)
	return err
}

func (s *RunStore) AddLog(ctx context.Context, id uuid.UUID, level, message string, meta []byte) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO run_logs (run_id, level, message, meta) VALUES ($1, $2, $3, $4)`, id, level, message, meta)
	return err
}
