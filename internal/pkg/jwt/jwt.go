package jwt

import (
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/infrastructure/config"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWT struct {
	Issuer             string
	AccessTokenSecret  string
	RefreshTokenSecret string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
}

func New(config *config.JWT) services.JWT {
	issuer := config.Issuer
	accessTokenSecret := config.AccessTokenSecret
	refreshTokenSecret := config.RefreshTokenSecret
	accessTokenTTL := config.AccessTokenTTL
	refreshTokenTTL := config.RefreshTokenTTL

	return &JWT{
		Issuer:             issuer,
		AccessTokenSecret:  accessTokenSecret,
		RefreshTokenSecret: refreshTokenSecret,
		AccessTokenTTL:     accessTokenTTL,
		RefreshTokenTTL:    refreshTokenTTL,
	}
}

func generateToken(userID, sessionID uuid.UUID, secret []byte, iss string, ttl time.Duration) (string, uuid.UUID, error) {
	jti := uuid.New()
	claims := services.JWTClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    iss,
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        jti.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodPS256, claims)
	signed, err := token.SignedString(secret)

	return signed, jti, err
}

func (jwt *JWT) IssueAccessToken(userID, sessionID uuid.UUID) (string, uuid.UUID, error) {
	return generateToken(userID, sessionID, []byte(jwt.AccessTokenSecret), jwt.Issuer, jwt.AccessTokenTTL)
}

func (jwt *JWT) IssueRefreshToken(userID, sessionID uuid.UUID) (string, uuid.UUID, error) {
	return generateToken(userID, sessionID, []byte(jwt.RefreshTokenSecret), jwt.Issuer, jwt.RefreshTokenTTL)
}

func (jwt *JWT) IssueTokenPair(userID, sessionID uuid.UUID) (string, uuid.UUID, string, uuid.UUID, error) {
	at, atJTI, err := jwt.IssueAccessToken(userID, sessionID)
	if err != nil {
		return "", uuid.UUID{}, "", uuid.UUID{}, err
	}

	rt, rtJTI, err := jwt.IssueRefreshToken(userID, sessionID)
	if err != nil {
		return "", uuid.UUID{}, "", uuid.UUID{}, err
	}

	return at, atJTI, rt, rtJTI, nil
}

func validateToken(secret []byte, token, expectedIss string) (*services.JWTClaims, error) {
	var claims services.JWTClaims

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(expectedIss),   // require iss
		jwt.WithLeeway(2*time.Minute), // allow small clock skew
		jwt.WithIssuedAt(),            // enforce iat presence
	)

	_, err := parser.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}

		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	return &claims, nil
}

func (jwt *JWT) ValidateAccessToken(token string) (*services.JWTClaims, error) {
	return validateToken([]byte(jwt.AccessTokenSecret), token, jwt.Issuer)
}

func (jwt *JWT) ValidateRefreshToken(token string) (*services.JWTClaims, error) {
	return validateToken([]byte(jwt.RefreshTokenSecret), token, jwt.Issuer)
}
