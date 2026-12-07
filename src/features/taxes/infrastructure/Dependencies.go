package infrastructure

import (
	"AlsaMedic-Api/src/features/taxes/application/use-cases"
	"AlsaMedic-Api/src/features/taxes/infrastructure/adapters"
	"AlsaMedic-Api/src/features/taxes/infrastructure/controllers"
	"AlsaMedic-Api/src/features/taxes/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterTaxesDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	repository := adapters.NewPostgreSQL(pool)

	routes.RegisterTaxesRoutes(router, jwtMiddleware, controllers.NewGetTaxesController(usecases.NewGetTaxesUseCase(repository)))
}
