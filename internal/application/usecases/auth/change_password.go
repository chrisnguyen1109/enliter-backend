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

type ChangePasswordUseCase struct {
	logger           logger.Logger
	userRepo         repositories.User
	refreshTokenRepo repositories.RefreshToken
}

func NewChangePasswordUseCase(logger logger.Logger, userRepo repositories.User, refreshTokenRepo repositories.RefreshToken) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		logger:           logger.With("component", "change_password"),
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (uc *ChangePasswordUseCase) Execute(ctx context.Context, claims *services.JWTClaims, body *dtos.ChangePasswordBody) (types.None, error) {
	user, err := uc.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return types.Empty, apperror.NewPasswordChangeFailed(err)
	} else if user == nil {
		return types.Empty, apperror.NewUserNotFound()
	}

	if !user.IsActive() {
		return types.Empty, apperror.NewAccountInactive()
	}

	if user.PasswordHash == nil || !helpers.VerifyPassword(body.CurrentPassword, *user.PasswordHash) {
		return types.Empty, apperror.NewIncorrectPassword()
	}

	user.Password = body.NewPassword
	if err = uc.userRepo.Update(ctx, user); err != nil {
		return types.Empty, apperror.NewPasswordChangeFailed(err)
	}

	uc.logger.DebugKV("Password changed successfully",
		"user_id", user.ID,
	)

	if err = uc.refreshTokenRepo.DeleteByUserID(ctx, user.ID); err != nil {
		return types.Empty, apperror.NewPasswordChangeFailed(err)
	}

	uc.logger.DebugKV("All refresh tokens for user revoked",
		"user_id", user.ID,
	)

	// TODO: send password change email

	return types.Empty, nil
}
