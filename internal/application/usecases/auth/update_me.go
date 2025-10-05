package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
)

type UpdateMeUseCase struct {
	logger   logger.Logger
	userRepo repositories.User
}

func NewUpdateMeUseCase(logger logger.Logger, userRepo repositories.User) *UpdateMeUseCase {
	return &UpdateMeUseCase{
		logger:   logger.With("component", "update_me"),
		userRepo: userRepo,
	}
}

func (uc *UpdateMeUseCase) Execute(ctx context.Context, claims *services.JWTClaims, body *dtos.UpdateMeBody) (*dtos.MeResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, apperror.NewUpdateMeFailed(err)
	} else if user == nil {
		return nil, apperror.NewUserNotFound()
	}

	if !user.IsActive() {
		return nil, apperror.NewAccountInactive()
	}

	if body.FirstName != nil {
		user.FirstName = *body.FirstName
	}

	if body.LastName != nil {
		user.LastName = *body.LastName
	}

	if body.PhoneNumber != nil {
		user.PhoneNumber = body.PhoneNumber
	}

	if body.Bio != nil {
		user.Bio = body.Bio
	}

	if err = uc.userRepo.Update(ctx, user); err != nil {
		return nil, apperror.NewUpdateMeFailed(err)
	}

	uc.logger.DebugKV("Update me successfully",
		"user_id", user.ID,
		"body", body,
	)

	return dtos.ToMeResponse(user), nil
}
