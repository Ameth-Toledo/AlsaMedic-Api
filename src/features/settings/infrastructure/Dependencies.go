package infrastructure

import (
	"AlsaMedic-Api/src/features/settings/application/use-cases"
	"AlsaMedic-Api/src/features/settings/infrastructure/adapters"
	"AlsaMedic-Api/src/features/settings/infrastructure/controllers"
	"AlsaMedic-Api/src/features/settings/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterSettingsDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	settingsRepository := adapters.NewPostgreSQL(pool)

	routes.RegisterSettingsRoutes(
		router,
		jwtMiddleware,
		controllers.NewGetSettingsController(usecases.NewGetSettingsUseCase(settingsRepository)),
		controllers.NewSaveSettingsController(usecases.NewSaveSettingsUseCase(settingsRepository)),
	)
}
