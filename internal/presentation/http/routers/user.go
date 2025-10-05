package routers

import (
	"enliter-backend/internal/application/guard"
	"enliter-backend/internal/pkg/wrapper"
	"enliter-backend/internal/presentation/http/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

type User struct {
	router  *gin.RouterGroup
	handler *handlers.User
	guard   *guard.Guard
}

func NewUser(router *gin.RouterGroup, handler *handlers.User, guard *guard.Guard) *User {
	return &User{
		router:  router,
		handler: handler,
		guard:   guard,
	}
}

func (ro *User) Setup() {
	ro.router.POST("",
		wrapper.HandlerWithClaims(
			ro.handler.CreateUser,
			wrapper.WithStatusCode(http.StatusCreated),
			wrapper.WithSuccessMessage("Created"),
		),
	)
}
