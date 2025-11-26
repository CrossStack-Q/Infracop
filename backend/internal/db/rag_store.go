package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RAGStore struct {
	pool *pgxpool.Pool
}

func NewRAGStore(pool *pgxpool.Pool) *RAGStore {
	return &RAGStore{pool}
}

func (s *RAGStore) Insert(ctx context.Context, text string, vec []float32) error {
	id := uuid.New()
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `INSERT INTO rag_embeddings (id, text, embedding, created_at) VALUES ($1,$2,$3,$4)`, id, text, vec, now)
	return err
}

func (s *RAGStore) Search(ctx context.Context, vec []float32, limit int) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, text FROM rag_embeddings ORDER BY embedding <=> $1 LIMIT $2`, vec, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []map[string]any
	for rows.Next() {
		var id uuid.UUID
		var t string
		if err := rows.Scan(&id, &t); err != nil {
			return nil, err
		}
		res = append(res, map[string]any{"id": id, "text": t})
	}
	return res, nil
}
