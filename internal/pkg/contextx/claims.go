package contextx

import (
	"enliter-backend/internal/application/services"

	"github.com/gin-gonic/gin"
)

func GetClaims(ctx *gin.Context) *services.JWTClaims {
	if claims, ok := ctx.Get("claims"); ok {
		return claims.(*services.JWTClaims)
	}

	return nil
}

func SetClaims(ctx *gin.Context, claims *services.JWTClaims) {
	ctx.Set("claims", claims)
}
