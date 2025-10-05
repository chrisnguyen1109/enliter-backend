package repositories

import (
	"context"
	"enliter-backend/internal/domain/models"

	"github.com/google/uuid"
)

type RefreshToken interface {
	Create(ctx context.Context, token *models.RefreshToken) error
	GetByJTIWithUser(ctx context.Context, jti uuid.UUID) (*models.RefreshToken, error)
	DeleteBySessionID(ctx context.Context, familyID uuid.UUID) error
	Update(ctx context.Context, token *models.RefreshToken) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}
