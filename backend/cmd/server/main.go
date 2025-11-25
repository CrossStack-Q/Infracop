package main

import (
	"fmt"

	"github.com/CrossStack-Q/InfraCop/backend/internal/config"
	"github.com/CrossStack-Q/InfraCop/backend/internal/db"
	"github.com/CrossStack-Q/InfraCop/backend/internal/logger"
	"github.com/CrossStack-Q/InfraCop/backend/internal/server"
	"go.uber.org/zap"
)

func main() {

	// Load Config ENV file
	config.Load()

	// Init Logger
	logger.Init(config.C.AppEnv)

	// connect DB
	db.Connect()

	// setup router
	r := server.SetupRouter()

	addr := fmt.Sprintf(":%s", config.C.AppPort)

	logger.Log.Info("InfraCop is running ", zap.String("port", config.C.AppPort))

	err := r.Run(addr)

	if err != nil {
		logger.Log.Fatal("failed to start server ", zap.Error(err))
	}

}
