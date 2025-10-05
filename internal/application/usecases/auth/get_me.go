package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
)

type GetMeUseCase struct {
	logger   logger.Logger
	userRepo repositories.User
}

func NewGetMeUseCase(logger logger.Logger, userRepo repositories.User) *GetMeUseCase {
	return &GetMeUseCase{
		logger:   logger.With("component", "get_me"),
		userRepo: userRepo,
	}
}

func (uc *GetMeUseCase) Execute(ctx context.Context, claims *services.JWTClaims) (*dtos.MeResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, apperror.NewGetMeFailed(err)
	}

	if user == nil {
		return nil, apperror.NewUserNotFound()
	}

	if !user.IsActive() {
		return nil, apperror.NewAccountInactive()
	}

	return dtos.ToMeResponse(user), nil
}
