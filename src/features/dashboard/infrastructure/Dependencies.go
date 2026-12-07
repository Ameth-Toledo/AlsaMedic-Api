package infrastructure

import (
	"AlsaMedic-Api/src/features/dashboard/application/use-cases"
	"AlsaMedic-Api/src/features/dashboard/infrastructure/adapters"
	"AlsaMedic-Api/src/features/dashboard/infrastructure/controllers"
	"AlsaMedic-Api/src/features/dashboard/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterDashboardDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	repository := adapters.NewPostgreSQL(pool)

	routes.RegisterDashboardRoutes(router, jwtMiddleware, controllers.NewGetDashboardController(usecases.NewGetDashboardUseCase(repository)))
}
