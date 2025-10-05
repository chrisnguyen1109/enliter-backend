package routers

import (
	"enliter-backend/internal/application/guard"
	"enliter-backend/internal/pkg/wrapper"
	"enliter-backend/internal/presentation/http/handlers"
	"enliter-backend/internal/presentation/http/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Auth struct {
	router  *gin.RouterGroup
	handler *handlers.Auth
	guard   *guard.Guard
}

func NewAuth(router *gin.RouterGroup, handler *handlers.Auth, guard *guard.Guard) *Auth {
	return &Auth{
		router:  router,
		handler: handler,
		guard:   guard,
	}
}

func (ro *Auth) Setup() {
	ro.router.POST("/invite/accept",
		wrapper.Handler(
			ro.handler.AcceptInvite,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Invitation accepted"),
		),
	)

	ro.router.POST(
		"/login",
		wrapper.Handler(
			ro.handler.Login,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Logged in"),
		),
	)

	ro.router.POST("/token/refresh",
		wrapper.Handler(
			ro.handler.RefreshToken,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Token refreshed"),
		),
	)

	ro.router.POST("/password/forgot",
		wrapper.Handler(
			ro.handler.ForgotPassword,
			wrapper.WithStatusCode(http.StatusAccepted),
			wrapper.WithSuccessMessage("Reset email sent"),
		),
	)

	ro.router.POST("/password/reset",
		wrapper.Handler(
			ro.handler.ResetPassword,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Password reset"),
		),
	)

	ro.router.Use(middlewares.RequireAuth(ro.guard))
	{
		ro.router.GET("/me",
			wrapper.HandlerWithClaims(
				ro.handler.GetMe,
				wrapper.WithStatusCode(http.StatusOK),
				wrapper.WithSuccessMessage("Retrieved"),
			),
		)

		ro.router.PUT("/me",
			wrapper.HandlerWithClaims(
				ro.handler.UpdateMe,
				wrapper.WithStatusCode(http.StatusOK),
				wrapper.WithSuccessMessage("Updated"),
			),
		)

		ro.router.POST("/logout",
			wrapper.HandlerWithClaims(
				ro.handler.Logout,
				wrapper.WithStatusCode(http.StatusOK),
				wrapper.WithSuccessMessage("Logged out"),
			),
		)

		ro.router.POST("/password/change",
			wrapper.HandlerWithClaims(
				ro.handler.ChangePassword,
				wrapper.WithStatusCode(http.StatusOK),
				wrapper.WithSuccessMessage("Password changed"),
			),
		)
	}
}
