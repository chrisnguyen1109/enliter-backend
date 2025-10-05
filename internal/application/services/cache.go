package services

import "context"

type Cache interface {
	SetPasswordResetToken(ctx context.Context, email, token string) error
	GetDelPasswordResetToken(ctx context.Context, email string) (*PasswordResetTokenValue, error)
}

type PasswordResetTokenValue struct {
	Token string `json:"token"`
}
