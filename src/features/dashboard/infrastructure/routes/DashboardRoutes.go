package routes

import (
	"AlsaMedic-Api/src/features/dashboard/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(router *gin.RouterGroup, jwtMiddleware gin.HandlerFunc, getDashboardController *controllers.GetDashboardController) {
	router.GET("/dashboard", jwtMiddleware, getDashboardController.Handle)
}
