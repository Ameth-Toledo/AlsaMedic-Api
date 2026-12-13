package routes

import (
	"AlsaMedic-Api/src/features/auth/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(
	router *gin.RouterGroup,
	registerController *controllers.RegisterController,
	loginController *controllers.LoginController,
	logoutController *controllers.LogoutController,
	meController *controllers.MeController,
	changePasswordController *controllers.ChangePasswordController,
	jwtMiddleware gin.HandlerFunc,
	registerGuard gin.HandlerFunc,
) {
	auth := router.Group("/auth")
	// Registrar usuarios exige sesión; solo el primer administrador se da de alta sin ella.
	auth.POST("/register", registerGuard, registerController.Handle)
	auth.POST("/login", loginController.Handle)
	auth.POST("/logout", logoutController.Handle)
	auth.GET("/me", jwtMiddleware, meController.Handle)
	auth.POST("/change-password", jwtMiddleware, changePasswordController.Handle)
}
