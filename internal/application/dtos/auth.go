package dtos

import (
	"enliter-backend/internal/domain/models"
	"enliter-backend/internal/pkg/helpers"
	"strings"

	"github.com/google/uuid"
)

type LoginBody struct {
	Email     string `json:"email"    binding:"required,email" example:"user@example.com"`
	Password  string `json:"password" binding:"required,min=8" example:"secret"`
	ClientIP  string `json:"-"`
	UserAgent string `json:"-"`
}

func (body *LoginBody) Transform() {
	body.Email = helpers.TrimNormalize(body.Email)
	body.Password = strings.TrimSpace(body.Password)
}

type LoginResponse struct {
	AccessToken  string `json:"accessToken"  example:"accessToken"`
	RefreshToken string `json:"refreshToken" example:"refreshToken"`
	TokenType    string `json:"tokenType"    example:"Bearer"`
}

func ToLoginResponse(accessToken, refreshToken string) *LoginResponse {
	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
	}
}

type RefreshTokenBody struct {
	RefreshToken string `json:"refreshToken" binding:"required" example:"refreshToken"`
	ClientIP     string `json:"-"`
	UserAgent    string `json:"-"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"accessToken"  example:"accessToken"`
	RefreshToken string `json:"refreshToken" example:"refreshToken"`
	TokenType    string `json:"tokenType"    example:"Bearer"`
}

func ToRefreshTokenResponse(accessToken, refreshToken string) *RefreshTokenResponse {
	return &RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
	}
}

type MeResponse struct {
	ID             uuid.UUID `json:"id"              example:"123e4567-e89b-12d3-a456-426655440000"`
	Email          string    `json:"email"           example:"user@example.com"`
	FirstName      string    `json:"firstName"      example:"John"`
	LastName       string    `json:"lastName"       example:"Doe"`
	PhoneNumber    *string   `json:"phoneNumber"    example:"1234567890"`
	Bio            *string   `json:"bio"             example:"Software engineer who loves Go and Kubernetes"`
	OrganizationID uuid.UUID `json:"organizationID" example:"123e4567-e89b-12d3-a456-426655440000"`
}

func ToMeResponse(user *models.User) *MeResponse {
	return &MeResponse{
		ID:             user.ID,
		Email:          user.Email,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		PhoneNumber:    user.PhoneNumber,
		Bio:            user.Bio,
		OrganizationID: *user.OrganizationID,
	}
}

type UpdateMeBody struct {
	FirstName   *string `json:"firstName"   binding:"omitempty,min=2,max=100" example:"John"`
	LastName    *string `json:"lastName"    binding:"omitempty,min=2,max=100" example:"Doe"`
	PhoneNumber *string `json:"phoneNumber" binding:"omitempty,min=8,max=15"  example:"1234567890"`
	Bio         *string `json:"bio"          binding:"omitempty,max=1000"      example:"Software engineer who loves Go and Kubernetes"`
}

type ForgotPasswordBody struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}

type ResetPasswordBody struct {
	Email    string `json:"email"    binding:"required,email" example:"user@example.com"`
	Token    string `json:"token"    binding:"required"       example:"token"`
	Password string `json:"password" binding:"required,min=8" example:"secret"`
}

func (body *ResetPasswordBody) Transform() {
	body.Password = strings.TrimSpace(body.Password)
}

type ChangePasswordBody struct {
	CurrentPassword string `json:"currentPassword" binding:"required"       example:"secret"`
	NewPassword     string `json:"newPassword"     binding:"required,min=8" example:"secret"`
}

func (body *ChangePasswordBody) Transform() {
	body.NewPassword = strings.TrimSpace(body.NewPassword)
}

type AcceptInviteBody struct {
	Token    string `json:"token"    binding:"required"       example:"token"`
	Password string `json:"password" binding:"required,min=8" example:"secret"`
}

func (body *AcceptInviteBody) Transform() {
	body.Password = strings.TrimSpace(body.Password)
}
