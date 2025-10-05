package auth

import (
	"context"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/types"
)

type LogoutUseCase struct {
	logger           logger.Logger
	refreshTokenRepo repositories.RefreshToken
}

func NewLogoutUseCase(logger logger.Logger, refreshTokenRepo repositories.RefreshToken) *LogoutUseCase {
	return &LogoutUseCase{
		logger:           logger.With("component", "logout"),
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, claims *services.JWTClaims) (types.None, error) {
	if err := uc.refreshTokenRepo.DeleteBySessionID(ctx, claims.SessionID); err != nil {
		return types.Empty, apperror.NewLogoutFailed(err)
	}

	uc.logger.DebugKV("Logout successfully",
		"user_id", claims.UserID,
		"token_family_id", claims.SessionID,
	)

	return types.Empty, nil
}
