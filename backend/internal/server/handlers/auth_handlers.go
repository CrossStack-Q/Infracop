package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/CrossStack-Q/InfraCop/backend/internal/auth"
	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	UserStore *db.UserStore
}

type registerReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role" binding:"required,oneof=admin operator viewer"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func NewAuthHandler(us *db.UserStore) *AuthHandler {
	return &AuthHandler{UserStore: us}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error_1": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	existing, err := h.UserStore.GetByEmail(ctx, req.Email)
	if err != nil {
		logger.Log.Error("failed checking user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error_2": err})
		return
	}
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error_3": "email already registered"})
		return
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Log.Error("failed hashing password", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error_4": "internal error"})
		return
	}

	u, err := h.UserStore.CreateUser(ctx, req.Email, hash, req.Role)
	if err != nil {
		logger.Log.Error("failed creating user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error_5": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":    u.ID,
		"email": u.Email,
		"role":  u.Role,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	u, err := h.UserStore.GetByEmail(ctx, req.Email)
	if err != nil {
		logger.Log.Error("error fetching user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if u == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !utils.CheckPasswordHash(req.Password, u.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	uid := u.ID
	token, err := auth.GenerateToken(uid, u.Email, u.Role, config.C.GetJWTExpiryHours())
	if err != nil {
		logger.Log.Error("failed generating token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
