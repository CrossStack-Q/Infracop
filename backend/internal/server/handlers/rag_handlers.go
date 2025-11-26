package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/gin-gonic/gin"
)

type RAGHandler struct {
	Store *db.RAGStore
}

type embReq struct {
	Text string    `json:"text"`
	Vec  []float32 `json:"vector"`
}

func NewRAGHandler(s *db.RAGStore) *RAGHandler {
	return &RAGHandler{Store: s}
}

func (h *RAGHandler) Insert(c *gin.Context) {
	var req embReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if err := h.Store.Insert(ctx, req.Text, req.Vec); err != nil {
		c.JSON(500, gin.H{"error": "insert failed"})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (h *RAGHandler) Search(c *gin.Context) {
	var req embReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	out, err := h.Store.Search(ctx, req.Vec, 5)
	if err != nil {
		c.JSON(500, gin.H{"error": "search failed"})
		return
	}
	b, _ := json.Marshal(out)
	c.Data(200, "application/json", b)
}
