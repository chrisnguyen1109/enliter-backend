package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/infrastructure/config"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/helpers"
	"enliter-backend/internal/pkg/logger"
	"time"

	"github.com/google/uuid"
)

type LoginUseCase struct {
	config           *config.JWT
	logger           logger.Logger
	userRepo         repositories.User
	refreshTokenRepo repositories.RefreshToken
	jwtService       services.JWT
}

func NewLoginUseCase(
	config *config.JWT,
	logger logger.Logger,
	userRepo repositories.User,
	refreshTokenRepo repositories.RefreshToken,
	jwtService services.JWT,
) *LoginUseCase {
	return &LoginUseCase{
		logger:           logger.With("component", "login"),
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtService:       jwtService,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, body *dtos.LoginBody) (*dtos.LoginResponse, error) {
	user, err := uc.userRepo.GetByEmail(ctx, body.Email)
	if err != nil {
		return nil, apperror.NewLoginFailed(err)
	}

	if user == nil {
		return nil, apperror.NewInvalidCredentials()
	}

	if !user.IsActive() || user.PasswordHash == nil {
		return nil, apperror.NewAccountInactive()
	}

	if !helpers.VerifyPassword(body.Password, *user.PasswordHash) {
		return nil, apperror.NewInvalidCredentials()
	}

	sessionID := uuid.New()

	at, _, rt, rtJTI, err := uc.jwtService.IssueTokenPair(user.ID, sessionID)
	if err != nil {
		return nil, apperror.NewLoginFailed(err)
	}

	expiresAt := time.Now().Add(uc.config.RefreshTokenTTL)
	if err = uc.refreshTokenRepo.Create(ctx, &models.RefreshToken{
		JTI:       rtJTI,
		UserID:    user.ID,
		SessionID: sessionID,
		ClientIP:  body.ClientIP,
		UserAgent: body.UserAgent,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, apperror.NewLoginFailed(err)
	}

	uc.logger.DebugKV("Login successfully",
		"user_id", user.ID,
		"email", user.Email,
	)

	return dtos.ToLoginResponse(at, rt), nil
}
