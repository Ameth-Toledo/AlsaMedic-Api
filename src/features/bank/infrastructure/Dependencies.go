package infrastructure

import (
	"AlsaMedic-Api/src/features/bank/application/use-cases"
	"AlsaMedic-Api/src/features/bank/infrastructure/adapters"
	"AlsaMedic-Api/src/features/bank/infrastructure/controllers"
	"AlsaMedic-Api/src/features/bank/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterBankDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	repository := adapters.NewPostgreSQL(pool)

	routes.RegisterBankRoutes(router, jwtMiddleware, controllers.NewGetBankController(usecases.NewGetBankUseCase(repository)))
}
