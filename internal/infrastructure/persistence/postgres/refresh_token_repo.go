package postgres

import (
	"context"
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/domain/repositories"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) repositories.RefreshToken {
	return &refreshTokenRepository{
		db: db,
	}
}

func (refreshTokenRepo *refreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	return refreshTokenRepo.db.WithContext(ctx).Create(token).Error
}

func (refreshTokenRepo *refreshTokenRepository) GetByJTIWithUser(
	ctx context.Context,
	jti uuid.UUID,
) (*models.RefreshToken, error) {
	var token models.RefreshToken

	if err := refreshTokenRepo.db.WithContext(ctx).Preload("User").Where("jti = ?", jti).First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &token, nil
}

func (refreshTokenRepo *refreshTokenRepository) DeleteBySessionID(ctx context.Context, familyID uuid.UUID) error {
	return refreshTokenRepo.db.WithContext(ctx).Where("session_id = ?", familyID).Delete(&models.RefreshToken{}).Error
}

func (refreshTokenRepo *refreshTokenRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return refreshTokenRepo.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
}

func (refreshTokenRepo *refreshTokenRepository) Update(ctx context.Context, token *models.RefreshToken) error {
	return refreshTokenRepo.db.WithContext(ctx).Save(token).Error
}
