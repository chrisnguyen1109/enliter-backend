package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
	"time"

	"github.com/google/uuid"
)

type RefreshTokenUseCase struct {
	config           *config.JWT
	logger           logger.Logger
	refreshTokenRepo repositories.RefreshToken
	jwtService       services.JWT
}

func NewRefreshTokenUseCase(
	config *config.JWT,
	logger logger.Logger,
	refreshTokenRepo repositories.RefreshToken,
	jwtService services.JWT,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		config:           config,
		logger:           logger.With("component", "refresh_token"),
		refreshTokenRepo: refreshTokenRepo,
		jwtService:       jwtService,
	}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, body *dtos.RefreshTokenBody) (*dtos.RefreshTokenResponse, error) {
	claims, err := uc.jwtService.ValidateRefreshToken(body.RefreshToken)
	if err != nil {
		return nil, apperror.NewUnauthorized("", err)
	}

	jti, err := uuid.Parse(claims.ID)
	if err != nil {
		return nil, apperror.NewUnauthorized("", err)
	}

	token, err := uc.refreshTokenRepo.GetByJTIWithUser(ctx, jti)
	if err != nil {
		return nil, apperror.NewRefreshTokenFailed(err)
	}

	if token == nil {
		return nil, apperror.NewUnauthorized("", "Refresh token not found")
	}

	if token.User == nil {
		uc.logger.DebugKV("User was deleted, cannot refresh token",
			"user_id", token.UserID,
		)

		return nil, apperror.NewUserNotFound()
	}

	if !token.User.IsActive() {
		uc.logger.DebugKV("User was inactive, cannot refresh token",
			"user_id", token.UserID,
		)

		return nil, apperror.NewAccountInactive()
	}

	if token.RevokedAt != nil {
		uc.logger.DebugKV("Refresh token reused, there is a risk that the token was stolen 😈",
			"user_id", token.UserID,
			"jti", token.JTI,
			"token_session_id", token.SessionID,
		)

		if token.ExpiresAt.After(time.Now()) {
			if err := uc.refreshTokenRepo.DeleteBySessionID(ctx, token.SessionID); err != nil {
				return nil, apperror.NewRefreshTokenFailed(err)
			}

			uc.logger.DebugKV("All refresh tokens in family revoked",
				"user_id", token.UserID,
				"token_family_id", token.SessionID,
			)
		}

		return nil, apperror.NewUnauthorized("", "Refresh token was revoked")
	}

	now := time.Now()
	token.RevokedAt = &now

	if err := uc.refreshTokenRepo.Update(ctx, token); err != nil {
		return nil, apperror.NewRefreshTokenFailed(err)
	}

	at, _, rt, rtJTI, err := uc.jwtService.IssueTokenPair(token.UserID, token.SessionID)
	if err != nil {
		return nil, apperror.NewRefreshTokenFailed(err)
	}

	expiresAt := time.Now().Add(uc.config.RefreshTokenTTL)
	if err := uc.refreshTokenRepo.Create(ctx, &models.RefreshToken{
		JTI:       rtJTI,
		UserID:    token.UserID,
		SessionID: token.SessionID,
		ClientIP:  body.ClientIP,
		UserAgent: body.UserAgent,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, apperror.NewRefreshTokenFailed(err)
	}

	uc.logger.DebugKV("Refresh token refreshed",
		"user_id", token.UserID,
		"token_session_id", token.SessionID,
	)

	return dtos.ToRefreshTokenResponse(at, rt), nil
}
