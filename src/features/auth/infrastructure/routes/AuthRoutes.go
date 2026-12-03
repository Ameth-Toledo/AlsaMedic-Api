package routes

import (
	"AlsaMedic-Api/src/features/auth/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(
	router *gin.RouterGroup,
	registerController *controllers.RegisterController,
	loginController *controllers.LoginController,
	meController *controllers.MeController,
	jwtMiddleware gin.HandlerFunc,
) {
	auth := router.Group("/auth")
	auth.POST("/register", registerController.Handle)
	auth.POST("/login", loginController.Handle)
	auth.GET("/me", jwtMiddleware, meController.Handle)
}
