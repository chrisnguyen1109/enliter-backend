package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/types"
)

type ResetPasswordUseCase struct {
	logger       logger.Logger
	userRepo     repositories.User
	cacheService services.Cache
}

func NewResetPasswordUseCase(logger logger.Logger, userRepo repositories.User, cacheService services.Cache) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{
		logger:       logger.With("component", "reset_password"),
		userRepo:     userRepo,
		cacheService: cacheService,
	}
}

func (uc *ResetPasswordUseCase) Execute(ctx context.Context, body *dtos.ResetPasswordBody) (types.None, error) {
	value, err := uc.cacheService.GetDelPasswordResetToken(ctx, body.Email)
	if err != nil {
		return types.Empty, apperror.NewPasswordResetFailed(err)
	} else if value == nil {
		return types.Empty, apperror.NewInvalidPasswordResetToken()
	}

	if value.Token != body.Token {
		return types.Empty, apperror.NewInvalidPasswordResetToken()
	}

	user, err := uc.userRepo.GetByEmail(ctx, body.Email)
	if err != nil {
		return types.Empty, apperror.NewPasswordResetFailed(err)
	} else if user == nil {
		return types.Empty, apperror.NewUserNotFound()
	}

	if !user.IsActive() {
		return types.Empty, apperror.NewAccountInactive()
	}

	user.Password = body.Password
	if err = uc.userRepo.Update(ctx, user); err != nil {
		return types.Empty, apperror.NewPasswordResetFailed(err)
	}

	uc.logger.DebugKV("Password reset successfully",
		"user_id", user.ID,
		"email", body.Email,
	)

	// TODO: send password change email

	return types.Empty, nil
}
