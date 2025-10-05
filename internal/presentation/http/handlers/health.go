package handlers

import (
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/usecases/health"
	"enliter-backend/internal/pkg/types"
	"enliter-backend/internal/pkg/wrapper"

	"github.com/gin-gonic/gin"
)

type Health struct {
	healthCheckUC   *health.HealthUseCase
	redinessCheckUC *health.RedinessCheckUseCase
}

func NewHealth(
	healthCheckUC *health.HealthUseCase,
	redinessCheckUC *health.RedinessCheckUseCase,
) *Health {
	return &Health{
		healthCheckUC:   healthCheckUC,
		redinessCheckUC: redinessCheckUC,
	}
}

func (handler *Health) HealthCheck(
	_ *gin.Context,
	_ *wrapper.Request[types.None, types.None, types.None, types.None],
) (*dtos.HealthCheckResponse, error) {
	return handler.healthCheckUC.Execute()
}

func (handler *Health) RedinessCheck(
	_ *gin.Context,
	_ *wrapper.Request[types.None, types.None, types.None, types.None],
) (*dtos.RedinessCheckResponse, error) {
	return handler.redinessCheckUC.Execute()
}
