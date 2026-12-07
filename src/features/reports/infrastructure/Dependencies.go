package infrastructure

import (
	"AlsaMedic-Api/src/features/reports/application/use-cases"
	"AlsaMedic-Api/src/features/reports/infrastructure/adapters"
	"AlsaMedic-Api/src/features/reports/infrastructure/controllers"
	"AlsaMedic-Api/src/features/reports/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterReportsDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	repository := adapters.NewPostgreSQL(pool)

	routes.RegisterReportsRoutes(router, jwtMiddleware, controllers.NewGetReportsController(usecases.NewGetReportsUseCase(repository)))
}
