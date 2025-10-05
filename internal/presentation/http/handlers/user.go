package handlers

import (
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/application/usecases/user"
	"enliter-backend/internal/pkg/types"
	"enliter-backend/internal/pkg/wrapper"

	"github.com/gin-gonic/gin"
)

type User struct {
	createUserUC *user.CreateUserUseCase
}

func NewUser(createUserUC *user.CreateUserUseCase) *User {
	return &User{
		createUserUC: createUserUC,
	}
}

func (handler *User) CreateUser(
	ctx *gin.Context,
	claims *services.JWTClaims,
	req *wrapper.Request[types.None, types.None, types.None, dtos.CreateUserBody],
) (*dtos.UserResponse, error) {
	return handler.createUserUC.Execute(ctx, claims, &req.Body)
}
