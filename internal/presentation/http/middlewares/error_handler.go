package middlewares

import (
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func ErrorHandler(log logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		if len(ctx.Errors) == 0 || ctx.Writer.Written() {
			return
		}

		err := ctx.Errors.Last().Err

		log.ErrorKV("Error occurred",
			"error", err,
			"request_id", contextx.GetRequestID(ctx),
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
		)

		response.Error(ctx, err)
	}
}
