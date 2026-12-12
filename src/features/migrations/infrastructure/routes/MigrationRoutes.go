package routes

import (
	"AlsaMedic-Api/src/features/migrations/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterMigrationRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	importLegacyBackupController *controllers.ImportLegacyBackupController,
) {
	migrations := router.Group("/migrations", jwtMiddleware)
	migrations.POST("", importLegacyBackupController.Handle)
}
