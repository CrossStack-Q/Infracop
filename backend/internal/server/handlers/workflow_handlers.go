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
)

type WorkflowHandler struct {
	Store *db.WorkflowStore
}

type createWorkflowReq struct {
	Name string          `json:"name" binding:"required"`
	Spec json.RawMessage `json:"spec" binding:"required"`
}

func NewWorkflowHandler(s *db.WorkflowStore) *WorkflowHandler {
	return &WorkflowHandler{Store: s}
}

func (h *WorkflowHandler) Create(c *gin.Context) {
	var req createWorkflowReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var owner *uuid.UUID
	userClaims, exists := c.Get("claims")
	if exists {
		if cl, ok := userClaims.(*auth.Claims); ok {
			uid, _ := uuid.Parse(cl.UserID)
			owner = &uid
		}
	}
	w, err := h.Store.Create(ctx, req.Name, owner, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	c.JSON(http.StatusCreated, w)
}

func (h *WorkflowHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	w, err := h.Store.Get(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *WorkflowHandler) List(c *gin.Context) {
	limit := 50
	offset := 0
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	list, err := h.Store.List(ctx, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req createWorkflowReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	w, err := h.Store.Update(ctx, id, req.Name, req.Spec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.Store.Delete(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	c.Status(http.StatusNoContent)
}
