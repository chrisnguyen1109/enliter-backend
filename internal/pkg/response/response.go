package response

import (
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/pagination"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    any            `json:"data,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
	Meta    *MetaResponse  `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Code    apperror.ErrorCode `json:"code"`
	Message string             `json:"message"`
	Details any                `json:"details,omitempty"`
}

type MetaResponse struct {
	Pagination *PaginationResponse `json:"pagination,omitempty"`
	Timestamp  any                 `json:"timestamp,omitempty"`
	RequestID  any                 `json:"request_id,omitempty"`
}

type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

func Success(ctx *gin.Context, status int, message string, data any) {
	if message == "" {
		message = http.StatusText(status)
	}

	response := Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    buildMeta(ctx, nil),
	}
	ctx.JSON(status, response)
}

func SuccessWithPagination(
	ctx *gin.Context,
	status int,
	message string,
	data any,
	total int64,
	pagination *pagination.Pagination,
) {
	if message == "" {
		message = http.StatusText(status)
	}

	pagRes := &PaginationResponse{
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: pagination.TotalPages(total),
		HasNext:    pagination.HasNext(total),
		HasPrev:    pagination.HasPrev(),
	}

	response := Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    buildMeta(ctx, pagRes),
	}

	ctx.JSON(status, response)
}

func Error(ctx *gin.Context, err error) {
	appErr, ok := apperror.IsAppError(err)
	if !ok {
		appErr = apperror.NewInternalServer("", err)
	}

	errRes := &ErrorResponse{
		Code:    appErr.Code,
		Message: appErr.Message,
	}

	if gin.IsDebugging() && appErr.Details != nil {
		errRes.Details = appErr.Details
	}

	ctx.AbortWithStatusJSON(appErr.Status, Response{
		Success: false,
		Message: appErr.Message,
		Error:   errRes,
		Meta:    buildMeta(ctx, nil),
	})
}

func buildMeta(ctx *gin.Context, pagRes *PaginationResponse) *MetaResponse {
	meta := &MetaResponse{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		RequestID: contextx.GetRequestID(ctx),
	}
	if pagRes != nil {
		meta.Pagination = pagRes
	}

	return meta
}
