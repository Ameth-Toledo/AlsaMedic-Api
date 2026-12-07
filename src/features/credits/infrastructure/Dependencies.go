package infrastructure

import (
	"AlsaMedic-Api/src/features/credits/application/use-cases"
	"AlsaMedic-Api/src/features/credits/infrastructure/adapters"
	"AlsaMedic-Api/src/features/credits/infrastructure/controllers"
	"AlsaMedic-Api/src/features/credits/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterCreditDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	creditRepository := adapters.NewPostgreSQL(pool)

	routes.RegisterCreditRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreateCreditController(usecases.NewCreateCreditUseCase(creditRepository)),
		controllers.NewListCreditsController(usecases.NewListCreditsUseCase(creditRepository)),
		controllers.NewGetCreditByIDController(usecases.NewGetCreditByIDUseCase(creditRepository)),
		controllers.NewDeleteCreditController(usecases.NewDeleteCreditUseCase(creditRepository)),
		controllers.NewRegisterCreditPaymentController(usecases.NewRegisterCreditPaymentUseCase(creditRepository)),
	)
}
