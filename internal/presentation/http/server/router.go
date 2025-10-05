package server

import (
	"enliter-backend/internal/application/guard"
	"enliter-backend/internal/application/usecases/auth"
	"enliter-backend/internal/application/usecases/health"
	"enliter-backend/internal/application/usecases/user"
	"enliter-backend/internal/infrastructure/cache/redis"
	"enliter-backend/internal/infrastructure/persistence/postgres"
	"enliter-backend/internal/pkg/healthchecker"
	"enliter-backend/internal/pkg/jwt"
	"enliter-backend/internal/presentation/http/handlers"
	"enliter-backend/internal/presentation/http/routers"
)

func (server *Server) setupRoutes() {
	server.logger.Info("Setting up routes...")

	userRepo := postgres.NewUserRepository(server.pg.GetDB())
	refreshTokenRepo := postgres.NewRefreshTokenRepository(server.pg.GetDB())

	cacheService := redis.NewCache(server.rd.GetClient())
	healthChecker := healthchecker.New(server.pg, server.rd)
	jwtService := jwt.New(server.jwtCfg)

	guard := guard.NewGuard(jwtService, server.logger, userRepo)

	healthCheckUC := health.NewHealthCheckUseCase(server.commonCfg, server.logger)
	redinessCheckUC := health.NewRedinessCheckUseCase(server.logger, healthChecker)

	loginUC := auth.NewLoginUseCase(server.jwtCfg, server.logger, userRepo, refreshTokenRepo, jwtService)
	getMeUC := auth.NewGetMeUseCase(server.logger, userRepo)
	updateMeUC := auth.NewUpdateMeUseCase(server.logger, userRepo)
	logoutUC := auth.NewLogoutUseCase(server.logger, refreshTokenRepo)
	refreshTokenUC := auth.NewRefreshTokenUseCase(server.jwtCfg, server.logger, refreshTokenRepo, jwtService)
	acceptInviteUC := auth.NewAcceptInviteUseCase(server.logger)
	resetPasswordUC := auth.NewResetPasswordUseCase(server.logger, userRepo, cacheService)
	forgotPasswordUC := auth.NewForgotPasswordUseCase(server.logger, userRepo, cacheService)
	changePasswordUC := auth.NewChangePasswordUseCase(server.logger, userRepo, refreshTokenRepo)

	createUserUC := user.NewCreateUserUseCase(server.logger, userRepo)

	healthHandler := handlers.NewHealth(healthCheckUC, redinessCheckUC)
	authHandler := handlers.NewAuth(loginUC, getMeUC, updateMeUC, logoutUC, refreshTokenUC, acceptInviteUC, resetPasswordUC, forgotPasswordUC, changePasswordUC)
	userHandler := handlers.NewUser(createUserUC)

	apiV1Routes := server.router.Group("/api/v1")

	heathRouter := routers.NewHealth(server.router.Group("/health"), healthHandler)
	authRouter := routers.NewAuth(apiV1Routes.Group("/auth"), authHandler, guard)
	userRouter := routers.NewUser(apiV1Routes.Group("/users"), userHandler, guard)

	heathRouter.Setup()
	authRouter.Setup()
	userRouter.Setup()

	server.logger.Info("Routes setup completed")
}
