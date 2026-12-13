package infrastructure

import (
	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/use-cases"
	"AlsaMedic-Api/src/features/auth/infrastructure/adapters"
	"AlsaMedic-Api/src/features/auth/infrastructure/controllers"
	"AlsaMedic-Api/src/features/auth/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterAuthDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtManager *security.JWTManager, registerGuard gin.HandlerFunc) {
	userRepository := adapters.NewPostgreSQL(pool)
	registerUseCase := usecases.NewRegisterUseCase(userRepository)
	loginUseCase := usecases.NewLoginUseCase(userRepository, jwtManager)
	getMeUseCase := usecases.NewGetMeUseCase(userRepository)
	changePasswordUseCase := usecases.NewChangePasswordUseCase(userRepository)

	registerController := controllers.NewRegisterController(registerUseCase)
	loginController := controllers.NewLoginController(loginUseCase, jwtManager)
	logoutController := controllers.NewLogoutController(jwtManager)
	meController := controllers.NewMeController(getMeUseCase)
	changePasswordController := controllers.NewChangePasswordController(changePasswordUseCase)

	routes.RegisterAuthRoutes(
		router,
		registerController,
		loginController,
		logoutController,
		meController,
		changePasswordController,
		security.JWTMiddleware(jwtManager),
		registerGuard,
	)
}
