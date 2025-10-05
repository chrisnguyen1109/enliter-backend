package dtos

import "enliter-backend/internal/pkg/types"

type HealthCheckResponse struct {
	Service string `json:"service" example:"enliter-backend"`
	Version string `json:"version" example:"1.0.0"`
}

type RedinessCheckResponse struct {
	Checks types.BoolMap `json:"checks" example:"{ \"postgres\": true, \"redis\": true }"` //nolint:golines
}
