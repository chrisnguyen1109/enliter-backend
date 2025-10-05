package routers

import (
	"enliter-backend/internal/pkg/wrapper"
	"enliter-backend/internal/presentation/http/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Health struct {
	router  *gin.RouterGroup
	handler *handlers.Health
}

func NewHealth(router *gin.RouterGroup, handler *handlers.Health) *Health {
	return &Health{
		router:  router,
		handler: handler,
	}
}

func (ro *Health) Setup() {
	ro.router.GET(
		"",
		wrapper.Handler(
			ro.handler.HealthCheck,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Healthy"),
		),
	)

	ro.router.GET(
		"/ready",
		wrapper.Handler(
			ro.handler.RedinessCheck,
			wrapper.WithStatusCode(http.StatusOK),
			wrapper.WithSuccessMessage("Ready"),
		),
	)
}
