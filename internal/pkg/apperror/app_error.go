package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code    ErrorCode
	Message string
	Status  int
	Details any
}

func (e *AppError) Error() string {
	errMsg := fmt.Sprintf("Code %s: %s", e.Code, e.Message)

	if e.Details != nil {
		errMsg = fmt.Sprintf("%s | details: %v", errMsg, e.Details)
	}

	return errMsg
}

func New(code ErrorCode, message string, status int, details any) *AppError {
	if code == "" {
		code = InternalServer
	}

	if message == "" {
		message = codeMessage[code]
	}

	if status == 0 {
		status = http.StatusInternalServerError
	}

	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Details: details,
	}
}

func IsAppError(err error) (*AppError, bool) {
	appErr := &AppError{}
	ok := errors.As(err, &appErr)

	return appErr, ok
}

func NewNotFound(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[NotFound]
	}

	return New(NotFound, message, http.StatusNotFound, details)
}

func NewUnauthorized(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[Unauthorized]
	}

	return New(Unauthorized, message, http.StatusUnauthorized, details)
}

func NewForbidden(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[Forbidden]
	}

	return New(Forbidden, message, http.StatusForbidden, details)
}

func NewBadRequest(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[BadRequest]
	}

	return New(BadRequest, message, http.StatusBadRequest, details)
}

func NewValidationFailed(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[ValidationFailed]
	}

	return New(ValidationFailed, message, http.StatusBadRequest, details)
}

func NewConflict(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[Conflict]
	}

	return New(Conflict, message, http.StatusConflict, details)
}

func NewInternalServer(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[InternalServer]
	}

	return New(InternalServer, message, http.StatusInternalServerError, details)
}

func NewTooManyRequests(message string, details any) *AppError {
	if message == "" {
		message = codeMessage[TooManyRequests]
	}

	return New(TooManyRequests, message, http.StatusTooManyRequests, details)
}

func NewInvalidCredentials() *AppError {
	message := codeMessage[InvalidCredentials]

	return New(InvalidCredentials, message, http.StatusBadRequest, nil)
}

func NewLoginFailed(details any) *AppError {
	message := codeMessage[LoginFailed]

	return New(InternalServer, message, http.StatusInternalServerError, details)
}

func NewAccountInactive() *AppError {
	message := codeMessage[AccountInactive]

	return New(AccountInactive, message, http.StatusForbidden, nil)
}

func NewRefreshTokenFailed(details any) *AppError {
	message := codeMessage[RefreshTokenFailed]

	return New(RefreshTokenFailed, message, http.StatusInternalServerError, details)
}

func NewLogoutFailed(details any) *AppError {
	message := codeMessage[LogoutFailed]

	return New(LogoutFailed, message, http.StatusInternalServerError, details)
}

func NewEmailAlreadyExists() *AppError {
	message := codeMessage[EmailAlreadyExists]

	return New(EmailAlreadyExists, message, http.StatusConflict, nil)
}

func NewUserNotFound() *AppError {
	message := codeMessage[UserNotFound]

	return New(UserNotFound, message, http.StatusNotFound, nil)
}

func NewGetMeFailed(details any) *AppError {
	message := codeMessage[GetMeFailed]

	return New(GetMeFailed, message, http.StatusInternalServerError, details)
}

func NewUpdateMeFailed(details any) *AppError {
	message := codeMessage[UpdateMeFailed]

	return New(UpdateMeFailed, message, http.StatusInternalServerError, details)
}

func NewPasswordChangeFailed(details any) *AppError {
	message := codeMessage[ChangePasswordFailed]

	return New(ChangePasswordFailed, message, http.StatusInternalServerError, details)
}

func NewIncorrectPassword() *AppError {
	message := codeMessage[IncorrectPassword]

	return New(IncorrectPassword, message, http.StatusBadRequest, nil)
}

func NewPasswordForgotFailed(details any) *AppError {
	message := codeMessage[PasswordForgotFailed]

	return New(PasswordForgotFailed, message, http.StatusInternalServerError, details)
}

func NewInvalidPasswordResetToken() *AppError {
	message := codeMessage[InvalidPasswordResetToken]

	return New(InvalidPasswordResetToken, message, http.StatusBadRequest, nil)
}

func NewPasswordResetFailed(details any) *AppError {
	message := codeMessage[PasswordResetFailed]

	return New(PasswordResetFailed, message, http.StatusInternalServerError, details)
}

func NewCreateUserFailed(details any) *AppError {
	message := codeMessage[CreateUserFailed]

	return New(CreateUserFailed, message, http.StatusInternalServerError, details)
}
