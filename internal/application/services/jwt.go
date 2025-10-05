package services

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWT interface {
	IssueAccessToken(userID, sessionID uuid.UUID) (string, uuid.UUID, error)
	IssueRefreshToken(userID, sessionID uuid.UUID) (string, uuid.UUID, error)
	IssueTokenPair(userID, sessionID uuid.UUID) (string, uuid.UUID, string, uuid.UUID, error)
	ValidateAccessToken(token string) (*JWTClaims, error)
	ValidateRefreshToken(token string) (*JWTClaims, error)
}

type JWTClaims struct {
	UserID    uuid.UUID `json:"user_id"`
	SessionID uuid.UUID `json:"session_id"`
	jwt.RegisteredClaims
}
