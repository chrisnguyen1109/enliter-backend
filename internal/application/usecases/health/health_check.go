package health

import (
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/buildinfo"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/pkg/logger"
)

type HealthUseCase struct {
	config *config.Common
	logger logger.Logger
}

func NewHealthCheckUseCase(config *config.Common, logger logger.Logger) *HealthUseCase {
	return &HealthUseCase{
		config: config,
		logger: logger.With("component", "health_check"),
	}
}

func (uc *HealthUseCase) Execute() (*dtos.HealthCheckResponse, error) {
	return &dtos.HealthCheckResponse{
		Service: uc.config.Name,
		Version: buildinfo.Version,
	}, nil
}
