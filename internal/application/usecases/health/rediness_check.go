package health

import (
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/types"
)

type RedinessCheckUseCase struct {
	logger        logger.Logger
	healthChecker services.HealthChecker
}

func NewRedinessCheckUseCase(logger logger.Logger, healthChecker services.HealthChecker) *RedinessCheckUseCase {
	return &RedinessCheckUseCase{
		logger:        logger.With("component", "rediness_check"),
		healthChecker: healthChecker,
	}
}

func (redinessCheckUseCase *RedinessCheckUseCase) Execute() (*dtos.RedinessCheckResponse, error) {
	return &dtos.RedinessCheckResponse{
		Checks: types.BoolMap{
			"postgres": redinessCheckUseCase.healthChecker.CheckPostgres(),
			"redis":    redinessCheckUseCase.healthChecker.CheckRedis(),
		},
	}, nil
}
