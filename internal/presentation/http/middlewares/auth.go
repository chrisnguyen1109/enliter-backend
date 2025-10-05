package middlewares

import (
	"enliter-backend/internal/application/guard"

	"github.com/gin-gonic/gin"
)

func RequireAuth(guard *guard.Guard) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := guard.CheckAuth(ctx); err != nil {
			_ = ctx.Error(err)
			return
		}

		ctx.Next()
	}
}

func RequirePermissions(guard *guard.Guard) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := guard.CheckPermissions(ctx); err != nil {
			_ = ctx.Error(err)
			return
		}

		ctx.Next()
	}
}
