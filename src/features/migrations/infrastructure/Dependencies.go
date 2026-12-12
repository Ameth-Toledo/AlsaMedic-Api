package infrastructure

import (
	"AlsaMedic-Api/src/features/migrations/application/use-cases"
	"AlsaMedic-Api/src/features/migrations/infrastructure/adapters"
	"AlsaMedic-Api/src/features/migrations/infrastructure/controllers"
	"AlsaMedic-Api/src/features/migrations/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterMigrationDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	repository := adapters.NewPostgreSQL(pool)

	routes.RegisterMigrationRoutes(
		router,
		jwtMiddleware,
		controllers.NewImportLegacyBackupController(usecases.NewImportLegacyBackupUseCase(repository)),
	)
}
