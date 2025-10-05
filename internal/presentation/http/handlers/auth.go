package handlers

import (
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/application/services"
	"enliter-backend/internal/application/usecases/auth"
	"enliter-backend/internal/pkg/types"
	"enliter-backend/internal/pkg/wrapper"

	"github.com/gin-gonic/gin"
)

type Auth struct {
	loginUC          *auth.LoginUseCase
	getMeUC          *auth.GetMeUseCase
	updateMeUC       *auth.UpdateMeUseCase
	logoutUC         *auth.LogoutUseCase
	refreshTokenUC   *auth.RefreshTokenUseCase
	acceptInviteUC   *auth.AcceptInviteUseCase
	resetPasswordUC  *auth.ResetPasswordUseCase
	forgotPasswordUC *auth.ForgotPasswordUseCase
	changePasswordUC *auth.ChangePasswordUseCase
}

func NewAuth(
	loginUC *auth.LoginUseCase,
	getMeUC *auth.GetMeUseCase,
	updateMeUC *auth.UpdateMeUseCase,
	logoutUC *auth.LogoutUseCase,
	refreshTokenUC *auth.RefreshTokenUseCase,
	acceptInviteUC *auth.AcceptInviteUseCase,
	resetPasswordUC *auth.ResetPasswordUseCase,
	forgotPasswordUC *auth.ForgotPasswordUseCase,
	changePasswordUC *auth.ChangePasswordUseCase,
) *Auth {
	return &Auth{
		loginUC:          loginUC,
		getMeUC:          getMeUC,
		updateMeUC:       updateMeUC,
		logoutUC:         logoutUC,
		refreshTokenUC:   refreshTokenUC,
		acceptInviteUC:   acceptInviteUC,
		resetPasswordUC:  resetPasswordUC,
		forgotPasswordUC: forgotPasswordUC,
		changePasswordUC: changePasswordUC,
	}
}

func (handler *Auth) Login(
	ctx *gin.Context,
	req *wrapper.Request[types.None, types.None, types.None, dtos.LoginBody],
) (*dtos.LoginResponse, error) {
	req.Body.ClientIP = ctx.ClientIP()
	req.Body.UserAgent = ctx.Request.UserAgent()

	return handler.loginUC.Execute(ctx.Request.Context(), &req.Body)
}

func (handler *Auth) GetMe(
	ctx *gin.Context,
	claims *services.JWTClaims,
	_ *wrapper.Request[types.None, types.None, types.None, types.None],
) (*dtos.MeResponse, error) {
	return handler.getMeUC.Execute(ctx, claims)
}

func (handler *Auth) UpdateMe(
	ctx *gin.Context,
	claims *services.JWTClaims,
	req *wrapper.Request[types.None, types.None, types.None, dtos.UpdateMeBody],
) (*dtos.MeResponse, error) {
	return handler.updateMeUC.Execute(ctx, claims, &req.Body)
}

func (handler *Auth) Logout(
	ctx *gin.Context,
	claims *services.JWTClaims,
	_ *wrapper.Request[types.None, types.None, types.None, types.None],
) (types.None, error) {
	return handler.logoutUC.Execute(ctx.Request.Context(), claims)
}

func (handler *Auth) RefreshToken(
	ctx *gin.Context,
	req *wrapper.Request[types.None, types.None, types.None, dtos.RefreshTokenBody],
) (*dtos.RefreshTokenResponse, error) {
	req.Body.ClientIP = ctx.ClientIP()
	req.Body.UserAgent = ctx.Request.UserAgent()

	return handler.refreshTokenUC.Execute(ctx.Request.Context(), &req.Body)
}

func (handler *Auth) ForgotPassword(
	ctx *gin.Context,
	req *wrapper.Request[types.None, types.None, types.None, dtos.ForgotPasswordBody],
) (types.None, error) {
	return handler.forgotPasswordUC.Execute(ctx.Request.Context(), &req.Body)
}

func (handler *Auth) ResetPassword(
	ctx *gin.Context,
	req *wrapper.Request[types.None, types.None, types.None, dtos.ResetPasswordBody],
) (types.None, error) {
	return handler.resetPasswordUC.Execute(ctx.Request.Context(), &req.Body)
}

func (handler *Auth) ChangePassword(
	ctx *gin.Context,
	claims *services.JWTClaims,
	req *wrapper.Request[types.None, types.None, types.None, dtos.ChangePasswordBody],
) (types.None, error) {
	return handler.changePasswordUC.Execute(ctx.Request.Context(), claims, &req.Body)
}

func (handler *Auth) AcceptInvite(
	ctx *gin.Context,
	req *wrapper.Request[types.None, types.None, types.None, dtos.AcceptInviteBody],
) (types.None, error) {
	return handler.acceptInviteUC.Execute(ctx.Request.Context(), &req.Body)
}
