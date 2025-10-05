package apperror

type ErrorCode string

const (
	NotFound         ErrorCode = "NOT_FOUND"
	Unauthorized     ErrorCode = "UNAUTHORIZED"
	Forbidden        ErrorCode = "FORBIDDEN"
	BadRequest       ErrorCode = "BAD_REQUEST"
	ValidationFailed ErrorCode = "VALIDATION_FAILED"
	Conflict         ErrorCode = "CONFLICT"
	InternalServer   ErrorCode = "INTERNAL_SERVER_ERROR"
	TooManyRequests  ErrorCode = "TOO_MANY_REQUESTS"

	InvalidCredentials        ErrorCode = "INVALID_CREDENTIALS" // #nosec G101
	LoginFailed               ErrorCode = "LOGIN_FAILED"
	AccountInactive           ErrorCode = "ACCOUNT_INACTIVE"
	RefreshTokenFailed        ErrorCode = "REFRESH_TOKEN_FAILED"
	LogoutFailed              ErrorCode = "LOGOUT_FAILED"
	GetMeFailed               ErrorCode = "GET_ME_FAILED"
	UpdateMeFailed            ErrorCode = "UPDATE_ME_FAILED"
	ChangePasswordFailed      ErrorCode = "CHANGE_PASSWORD_FAILED"
	IncorrectPassword         ErrorCode = "INCORRECT_PASSWORD"
	PasswordForgotFailed      ErrorCode = "PASSWORD_FORGOT_FAILED"
	InvalidPasswordResetToken ErrorCode = "INVALID_PASSWORD_RESET_TOKEN"
	PasswordResetFailed       ErrorCode = "PASSWORD_RESET_FAILED"

	EmailAlreadyExists ErrorCode = "EMAIL_ALREADY_EXISTS"
	UserNotFound       ErrorCode = "USER_NOT_FOUND"
	CreateUserFailed   ErrorCode = "CREATE_USER_FAILED"
)

var codeMessage = map[ErrorCode]string{
	NotFound:         "Resource not found",
	Unauthorized:     "Authentication required",
	Forbidden:        "Access denied",
	BadRequest:       "The request is invalid",
	ValidationFailed: "Validation failed",
	Conflict:         "Resource already exists",
	InternalServer:   "Internal Server Error",
	TooManyRequests:  "Rate limit exceeded",

	InvalidCredentials:        "Invalid credentials",
	LoginFailed:               "Failed to login",
	AccountInactive:           "Account is currently inactive",
	RefreshTokenFailed:        "Failed to refresh token",
	LogoutFailed:              "Failed to logout",
	GetMeFailed:               "Failed to get profile",
	UpdateMeFailed:            "Failed to update profile",
	ChangePasswordFailed:      "Failed to change password",
	IncorrectPassword:         "Incorrect password",
	PasswordForgotFailed:      "Failed to send password reset email",
	InvalidPasswordResetToken: "Invalid password reset token",
	PasswordResetFailed:       "Failed to reset password",

	EmailAlreadyExists: "Email already exists",
	UserNotFound:       "User not found",
	CreateUserFailed:   "Failed to create user",
}
