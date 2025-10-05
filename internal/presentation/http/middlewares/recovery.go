package middlewares

import (
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/response"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func Recovery(log logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.ErrorKV("Panic recovered",
					"error", err,
					"request_id", contextx.GetRequestID(ctx),
					"method", ctx.Request.Method,
					"path", ctx.Request.URL.Path,
					"stack", string(debug.Stack()),
				)

				response.Error(ctx, apperror.NewInternalServer("", err))
			}
		}()

		ctx.Next()
	}
}
