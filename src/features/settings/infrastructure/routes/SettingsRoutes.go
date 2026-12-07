package routes

import (
	"AlsaMedic-Api/src/features/settings/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSettingsRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	getSettingsController *controllers.GetSettingsController,
	saveSettingsController *controllers.SaveSettingsController,
) {
	settings := router.Group("/settings", jwtMiddleware)
	settings.GET("", getSettingsController.Handle)
	settings.PUT("", saveSettingsController.Handle)
}
