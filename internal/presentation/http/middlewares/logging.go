package middlewares

import (
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/logger"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Logging(log logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.Request.URL.Path
		query := ctx.Request.URL.RawQuery

		ctx.Next()

		latency := time.Since(start)
		requestID := contextx.GetRequestID(ctx)
		status := ctx.Writer.Status()
		clientIP := ctx.ClientIP()
		method := ctx.Request.Method
		userAgent := ctx.Request.UserAgent()

		fields := []any{
			"status", status,
			"method", method,
			"path", path,
			"latency_ms", latency.Milliseconds(),
			"client_ip", clientIP,
			"user_agent", userAgent,
		}

		if requestID != "" {
			fields = append(fields, "request_id", requestID)
		}

		if query != "" {
			fields = append(fields, "query", query)
		}

		switch {
		case status >= http.StatusInternalServerError:
			log.ErrorKV("HTTP Request", fields...)
		case status >= http.StatusBadRequest:
			log.WarnKV("HTTP Request", fields...)
		default:
			log.InfoKV("HTTP Request", fields...)
		}
	}
}
