package server

import (
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/middleware"
	"github.com/CrossStack-Q/InfraCop/backend/internal/server/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRouter(userStore *db.UserStore) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	authH := handlers.NewAuthHandler(userStore)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", authH.Register)
		v1.POST("/auth/login", authH.Login)
	}

	protected := v1.Group("/admin")
	protected.Use(middleware.RequireRole(middleware.RoleAdmin, middleware.RoleOperator))
	{
		protected.GET("/whoami", func(c *gin.Context) {
			claims, _ := c.Get("claims")
			c.JSON(200, gin.H{"claims": claims})
		})
	}

	return r
}
