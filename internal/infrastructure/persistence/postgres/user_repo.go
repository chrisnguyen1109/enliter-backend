package postgres

import (
	"context"
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/domain/repositories"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repositories.User {
	return &userRepository{
		db: db,
	}
}

func (userRepo *userRepository) Create(ctx context.Context, user *models.User) error {
	return userRepo.db.WithContext(ctx).Create(user).Error
}

func (userRepo *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User

	if err := userRepo.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &user, nil
}

func (userRepo *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	if err := userRepo.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &user, nil
}

func (userRepo *userRepository) Update(ctx context.Context, user *models.User) error {
	return userRepo.db.WithContext(ctx).Save(user).Error
}

func (userRepo *userRepository) Delete(ctx context.Context, user *models.User) error {
	return userRepo.db.WithContext(ctx).Delete(user).Error
}
