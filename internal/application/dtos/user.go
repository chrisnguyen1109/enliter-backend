package dtos

import (
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/pkg/enum"
	"enliter-backend/internal/pkg/helpers"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID             uuid.UUID       `json:"id"              example:"123e4567-e89b-12d3-a456-426655440000"`
	Email          string          `json:"email"           example:"user@example.com"`
	FirstName      string          `json:"firstName"      example:"John"`
	LastName       string          `json:"lastName"       example:"Doe"`
	PhoneNumber    *string         `json:"phoneNumber"    example:"1234567890"`
	Bio            *string         `json:"bio"             example:"Software engineer who loves Go and Kubernetes"`
	Status         enum.UserStatus `json:"status"          example:"active"`
	OrganizationID uuid.UUID       `json:"organizationID" example:"123e4567-e89b-12d3-a456-426655440000"`
}

func ToUserResponse(user *models.User) *UserResponse {
	return &UserResponse{
		ID:             user.ID,
		Email:          user.Email,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		PhoneNumber:    user.PhoneNumber,
		Bio:            user.Bio,
		Status:         user.GetStatus(),
		OrganizationID: *user.OrganizationID,
	}
}

type CreateUserBody struct {
	Email          string    `json:"email"           binding:"required,email"         example:"user@example.com"`
	FirstName      string    `json:"firstName"      binding:"required,min=2,max=100" example:"John"`
	LastName       string    `json:"lastName"       binding:"required,min=2,max=100" example:"Doe"`
	PhoneNumber    *string   `json:"phoneNumber"    binding:"omitempty,min=8,max=15" example:"1234567890"`
	Bio            *string   `json:"bio"             binding:"omitempty,max=1000"     example:"Software engineer who loves Go and Kubernetes"`
	OrganizationID uuid.UUID `json:"organizationID" binding:"required"               example:"123e4567-e89b-12d3-a456-426655440000"`
}

func (body *CreateUserBody) Transform() {
	body.Email = helpers.TrimNormalize(body.Email)
}

type ListUserQuery struct {
	Limit  int `query:"limit"  binding:"omitempty,min=10,max=200" example:"10"`
	Offset int `query:"offset" binding:"omitempty,min=0"          example:"0"`
}

type ListUserResponse struct {
	Users []*UserResponse `json:"users"`
}
