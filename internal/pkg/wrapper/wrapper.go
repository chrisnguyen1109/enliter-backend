package wrapper

import (
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/pkg/apperror"
	"enliter-backend/internal/pkg/contextx"
	"enliter-backend/internal/pkg/response"
	"enliter-backend/internal/pkg/types"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Options struct {
	StatusCode     int
	SuccessMessage string
}

type OptionFunc func(*Options)

type Validatable interface{ Validate() error }

type Transformable interface{ Transform() }

type Request[P, H, Q, B any] struct {
	Param  P
	Header H
	Query  Q
	Body   B
}

type HandlerFunc[P, H, Q, B, R any] func(ctx *gin.Context, req *Request[P, H, Q, B]) (R, error)

type HandlerWithClaimsFunc[P, H, Q, B, R any] func(ctx *gin.Context, claims *services.JWTClaims, req *Request[P, H, Q, B]) (R, error)

func Handler[P, H, Q, B, R any](handler HandlerFunc[P, H, Q, B, R], optFns ...OptionFunc) gin.HandlerFunc {
	options := buildOptions(optFns...)

	return func(ctx *gin.Context) {
		req, err := bindRequest[P, H, Q, B](ctx)
		if err != nil {
			details := formatValidationErrors(err)
			_ = ctx.Error(apperror.NewValidationFailed("", details))

			return
		}

		result, err := handler(ctx, req)
		if err != nil {
			_ = ctx.Error(err)

			return
		}

		responseSuccess(ctx, options.StatusCode, options.SuccessMessage, result)
	}
}

func HandlerWithClaims[P, H, Q, B, R any](
	handler HandlerWithClaimsFunc[P, H, Q, B, R],
	optFns ...OptionFunc,
) gin.HandlerFunc {
	options := buildOptions(optFns...)

	return func(ctx *gin.Context) {
		claims := contextx.GetClaims(ctx)
		if claims == nil {
			_ = ctx.Error(apperror.NewUnauthorized("", "Missing claims"))

			return
		}

		req, err := bindRequest[P, H, Q, B](ctx)
		if err != nil {
			details := formatValidationErrors(err)
			_ = ctx.Error(apperror.NewValidationFailed("", details))

			return
		}

		result, err := handler(ctx, claims, req)
		if err != nil {
			_ = ctx.Error(err)

			return
		}

		responseSuccess(ctx, options.StatusCode, options.SuccessMessage, result)
	}
}

func buildOptions(opts ...OptionFunc) *Options {
	defaultOpts := &Options{
		StatusCode:     http.StatusOK,
		SuccessMessage: "OK",
	}

	for _, opt := range opts {
		opt(defaultOpts)
	}

	return defaultOpts
}

func responseSuccess(ctx *gin.Context, statusCode int, message string, result any) {
	if transformable, ok := result.(Transformable); ok {
		transformable.Transform()
	}

	response.Success(ctx, statusCode, message, result)
}

func bindRequest[P, H, Q, B any](ctx *gin.Context) (*Request[P, H, Q, B], error) {
	var (
		req Request[P, H, Q, B]
		err error
	)

	req.Param, err = bindAndValidate[P](ctx.ShouldBindUri)
	if err != nil {
		return &req, err
	}

	req.Header, err = bindAndValidate[H](ctx.ShouldBindHeader)
	if err != nil {
		return &req, err
	}

	req.Query, err = bindAndValidate[Q](ctx.ShouldBindQuery)
	if err != nil {
		return &req, err
	}

	req.Body, err = bindAndValidate[B](ctx.ShouldBind)
	if err != nil {
		return &req, err
	}

	return &req, nil
}

func WithStatusCode(code int) OptionFunc {
	return func(opts *Options) {
		opts.StatusCode = code
	}
}

func WithSuccessMessage(message string) OptionFunc {
	return func(opts *Options) {
		opts.SuccessMessage = message
	}
}

func bindAndValidate[T any](bindFunc func(obj any) error) (T, error) {
	var out T

	if _, isNone := any(out).(types.None); isNone {
		return out, nil
	}

	if err := bindFunc(&out); err != nil {
		return out, err
	}

	if validatable, ok := any(&out).(Validatable); ok {
		if err := validatable.Validate(); err != nil {
			return out, err
		}
	}

	if transformable, ok := any(&out).(Transformable); ok {
		transformable.Transform()
	}

	return out, nil
}

func formatValidationErrors(err error) map[string]string {
	details := make(map[string]string)

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return nil
	}

	for _, e := range valErrs {
		details[e.Field()] = fmt.Sprintf("%s failed validation: %s %s", e.Namespace(), e.Tag(), e.Param())
	}

	return details
}
