package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/tools"
	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	Exec tools.Executor
}

type agentReq struct {
	StepType string         `json:"type"`
	Args     map[string]any `json:"args"`
}

func NewAgentHandler(exec tools.Executor) *AgentHandler {
	return &AgentHandler{Exec: exec}
}

func (h *AgentHandler) Execute(c *gin.Context) {
	var req agentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	step := tools.Step{Type: req.StepType, Args: req.Args}
	res, err := h.Exec.ExecuteStep(ctx, step)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"ok": false, "err": err.Error()})
		return
	}
	b, _ := json.Marshal(res)
	c.Data(200, "application/json", b)
}
