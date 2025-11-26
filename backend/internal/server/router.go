package server

import (
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/middleware"
	"github.com/CrossStack-Q/InfraCop/backend/internal/server/handlers"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func SetupRouter(userStore *db.UserStore, wfStore *db.WorkflowStore, runStore *db.RunStore, redisClient *redis.Client) *gin.Engine {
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

	// workflow
	wfH := handlers.NewWorkflowHandler(wfStore)
	v1.GET("/workflows", middleware.RequireRole(middleware.RoleViewer, middleware.RoleOperator, middleware.RoleAdmin), wfH.List)
	v1.POST("/workflows", middleware.RequireRole(middleware.RoleOperator, middleware.RoleAdmin), wfH.Create)
	v1.GET("/workflows/:id", middleware.RequireRole(middleware.RoleViewer, middleware.RoleOperator, middleware.RoleAdmin), wfH.Get)
	v1.PUT("/workflows/:id", middleware.RequireRole(middleware.RoleOperator, middleware.RoleAdmin), wfH.Update)
	v1.DELETE("/workflows/:id", middleware.RequireRole(middleware.RoleAdmin), wfH.Delete)

	runH := handlers.NewRunHandler(runStore, redisClient)
	v1.POST("/runs", middleware.RequireRole(middleware.RoleOperator, middleware.RoleAdmin), runH.Start)
	v1.GET("/runs/:id", middleware.RequireRole(middleware.RoleViewer, middleware.RoleOperator, middleware.RoleAdmin), runH.Get)

	return r
}
