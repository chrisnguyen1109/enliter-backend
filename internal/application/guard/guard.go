package guard

import (
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/logger"
	"strings"

	"github.com/gin-gonic/gin"
)

type Guard struct {
	jwtService services.JWT
	logger     logger.Logger
	userRepo   repositories.User
}

func NewGuard(jwtService services.JWT, logger logger.Logger, userRepo repositories.User) *Guard {
	return &Guard{
		jwtService: jwtService,
		logger:     logger.With("component", "guard"),
		userRepo:   userRepo,
	}
}

func (guard *Guard) CheckAuth(ctx *gin.Context) error {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" {
		return apperror.NewUnauthorized("", "Missing authorization header")
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := guard.jwtService.ValidateAccessToken(token)
	if err != nil {
		return apperror.NewUnauthorized("", err)
	}

	contextx.SetClaims(ctx, claims)

	return nil
}

func (guard *Guard) CheckPermissions(_ *gin.Context) error {
	return nil
}
