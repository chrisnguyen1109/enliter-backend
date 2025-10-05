package server

import (
	"context"
	"enliter-backend/internal/infrastructure/cache/redis"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/infrastructure/persistence/postgres"
	"enliter-backend/internal/pkg/enum"
	"enliter-backend/internal/pkg/logger"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	commonCfg  *config.Common
	serverCfg  *config.Server
	jwtCfg     *config.JWT
	logger     logger.Logger
	pg         *postgres.Postgres
	rd         *redis.Redis
	router     *gin.Engine
	httpServer *http.Server
}

func New(
	commonCfg *config.Common,
	serverCfg *config.Server,
	jwtCfg *config.JWT,
	logger logger.Logger,
	pg *postgres.Postgres,
	rd *redis.Redis,
) *Server {
	ginMode := getGinMode(commonCfg.Environment)
	gin.SetMode(ginMode)

	router := gin.New()

	httpServer := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", serverCfg.Host, serverCfg.Port),
		Handler: router,
		// Slowloris protection: bound header read time
		ReadHeaderTimeout: 5 * time.Second,
	}

	server := &Server{
		commonCfg:  commonCfg,
		serverCfg:  serverCfg,
		jwtCfg:     jwtCfg,
		logger:     logger.With("component", "server"),
		pg:         pg,
		rd:         rd,
		router:     router,
		httpServer: httpServer,
	}

	server.setupMiddlewares()
	server.setupRoutes()

	return server
}

func getGinMode(environment enum.Environment) string {
	switch environment {
	case enum.EnvProduction:
		return gin.ReleaseMode
	case enum.EnvStaging:
		return gin.TestMode
	case enum.EnvDevelopment:
		return gin.DebugMode
	default:
		return gin.DebugMode
	}
}

func (server *Server) Run() error {
	server.logger.InfoKV("Starting HTTP server",
		"host", server.serverCfg.Host,
		"port", server.serverCfg.Port,
		"environment", server.commonCfg.Environment,
	)

	return server.httpServer.ListenAndServe()
}

func (server *Server) Shutdown(ctx context.Context) error {
	server.logger.Info("Shutting down HTTP server...")

	return server.httpServer.Shutdown(ctx)
}
