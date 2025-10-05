package server

import (
	"enliter-backend/internal/presentation/http/middlewares"

	"github.com/gin-contrib/cors"
)

func (server *Server) setupMiddlewares() {
	server.logger.Info("Setting up middlewares...")

	server.router.Use(middlewares.Logging(server.logger))
	server.router.Use(middlewares.Recovery(server.logger))
	server.router.Use(middlewares.ErrorHandler(server.logger))
	server.router.Use(middlewares.RequestID())
	server.router.Use(cors.Default())

	server.logger.InfoKV("Middlewares setup completed",
		"environment", server.commonCfg.Environment,
		"logging", "enabled",
		"recovery", "enabled",
		"error_handler", "enabled",
		"request_id", "enabled",
		"cors", "enabled",
	)
}
