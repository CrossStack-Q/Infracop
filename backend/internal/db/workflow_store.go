package db

import (
	"context"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Workflow struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	OwnerID   *uuid.UUID `json:"owner_id,omitempty"`
	Spec      []byte     `json:"spec"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type WorkflowStore struct {
	pool *pgxpool.Pool
}

func NewWorkflowStore(pool *pgxpool.Pool) *WorkflowStore {
	return &WorkflowStore{pool: pool}
}

func (s *WorkflowStore) Create(ctx context.Context, name string, ownerID *uuid.UUID, spec []byte) (*Workflow, error) {
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO workflows (id, name, owner_id, spec, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
	`, id, name, ownerID, spec, now)
	if err != nil {
		logger.Log.Error("create workflow failed", zap.Error(err))
		return nil, err
	}
	return &Workflow{ID: id, Name: name, OwnerID: ownerID, Spec: spec, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *WorkflowStore) Get(ctx context.Context, id uuid.UUID) (*Workflow, error) {
	row := s.pool.QueryRow(ctx, `SELECT id, name, owner_id, spec, created_at, updated_at FROM workflows WHERE id = $1`, id)
	var w Workflow
	var ownerID *uuid.UUID
	err := row.Scan(&w.ID, &w.Name, &ownerID, &w.Spec, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	w.OwnerID = ownerID
	return &w, nil
}

func (s *WorkflowStore) List(ctx context.Context, limit, offset int) ([]*Workflow, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, owner_id, spec, created_at, updated_at FROM workflows ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*Workflow
	for rows.Next() {
		var w Workflow
		var ownerID *uuid.UUID
		if err := rows.Scan(&w.ID, &w.Name, &ownerID, &w.Spec, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		w.OwnerID = ownerID
		res = append(res, &w)
	}
	return res, nil
}

func (s *WorkflowStore) Update(ctx context.Context, id uuid.UUID, name string, spec []byte) (*Workflow, error) {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `UPDATE workflows SET name=$1, spec=$2, updated_at=$3 WHERE id=$4`, name, spec, now, id)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *WorkflowStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM workflows WHERE id = $1`, id)
	return err
}
