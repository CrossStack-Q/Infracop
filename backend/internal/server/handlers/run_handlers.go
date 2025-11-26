package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/auth"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RunHandler struct {
	RunStore *db.RunStore
	Redis    *redis.Client
}

type startRunReq struct {
	WorkflowID *uuid.UUID      `json:"workflow_id,omitempty"`
	Input      json.RawMessage `json:"input,omitempty"`
}

func NewRunHandler(rs *db.RunStore, r *redis.Client) *RunHandler {
	return &RunHandler{RunStore: rs, Redis: r}
}

func (h *RunHandler) Start(c *gin.Context) {
	var req startRunReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var initiator *uuid.UUID
	userClaims, exists := c.Get("claims")
	if exists {
		if cl, ok := userClaims.(*auth.Claims); ok {
			uid, _ := uuid.Parse(cl.UserID)
			initiator = &uid
		}
	}
	r, err := h.RunStore.Create(ctx, req.WorkflowID, initiator, req.Input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	if err := h.Redis.RPush(ctx, "runs:queue", r.ID.String()).Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "queue failed"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"run_id": r.ID})
}

func (h *RunHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	r, err := h.RunStore.Get(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, r)
}
