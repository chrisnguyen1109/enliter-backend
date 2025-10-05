package user

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/domain/repositories"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/logger"
)

type CreateUserUseCase struct {
	logger   logger.Logger
	userRepo repositories.User
}

func NewCreateUserUseCase(logger logger.Logger, userRepo repositories.User) *CreateUserUseCase {
	return &CreateUserUseCase{
		logger:   logger.With("component", "create_user"),
		userRepo: userRepo,
	}
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, _ *services.JWTClaims, body *dtos.CreateUserBody) (*dtos.UserResponse, error) {
	if exists, err := uc.userRepo.GetByEmail(ctx, body.Email); err != nil {
		return nil, apperror.NewCreateUserFailed(err)
	} else if exists != nil {
		return nil, apperror.NewEmailAlreadyExists()
	}

	user := &models.User{
		Email:          body.Email,
		FirstName:      body.FirstName,
		LastName:       body.LastName,
		PhoneNumber:    body.PhoneNumber,
		Bio:            body.Bio,
		OrganizationID: &body.OrganizationID,
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, apperror.NewCreateUserFailed(err)
	}

	uc.logger.DebugKV("Create user successfully",
		"user_id", user.ID,
		"body", body,
	)

	return dtos.ToUserResponse(user), nil
}
