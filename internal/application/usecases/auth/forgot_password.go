package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/helpers"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/types"
)

type ForgotPasswordUseCase struct {
	logger       logger.Logger
	userRepo     repositories.User
	cacheService services.Cache
}

func NewForgotPasswordUseCase(logger logger.Logger, userRepo repositories.User, cacheService services.Cache) *ForgotPasswordUseCase {
	return &ForgotPasswordUseCase{
		logger:       logger.With("component", "forgot_password"),
		userRepo:     userRepo,
		cacheService: cacheService,
	}
}

func (uc *ForgotPasswordUseCase) Execute(ctx context.Context, body *dtos.ForgotPasswordBody) (types.None, error) {
	user, err := uc.userRepo.GetByEmail(ctx, body.Email)
	if err != nil {
		return types.Empty, apperror.NewPasswordForgotFailed(err)
	} else if user == nil {
		return types.Empty, apperror.NewUserNotFound()
	}

	if !user.IsActive() {
		return types.Empty, apperror.NewIncorrectPassword()
	}

	token, err := helpers.NewOpaqueToken(32)
	if err != nil {
		return types.Empty, apperror.NewPasswordForgotFailed(err)
	}

	if err = uc.cacheService.SetPasswordResetToken(ctx, body.Email, token); err != nil {
		return types.Empty, apperror.NewPasswordForgotFailed(err)
	}

	uc.logger.DebugKV("Set password reset token in cache",
		"user_id", user.ID,
		"email", body.Email,
	)

	// TODO: send password reset email

	return types.Empty, nil
}
