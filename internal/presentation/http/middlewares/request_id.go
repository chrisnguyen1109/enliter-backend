package middlewares

import (
	"enliter-backend/internal/pkg/contextx"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDHeader = "X-Request-ID"

func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := ctx.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		contextx.SetRequestID(ctx, requestID)
		ctx.Header(RequestIDHeader, requestID)

		ctx.Next()
	}
}
