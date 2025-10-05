package contextx

import "github.com/gin-gonic/gin"

const RequestIDKey = "request_id"

func GetRequestID(ctx *gin.Context) string {
	if requestID, ok := ctx.Get(RequestIDKey); ok {
		return requestID.(string)
	}

	return ""
}

func SetRequestID(ctx *gin.Context, requestID string) {
	ctx.Set(RequestIDKey, requestID)
}
