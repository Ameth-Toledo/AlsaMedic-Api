package infrastructure

import (
	"AlsaMedic-Api/src/features/quotations/application/use-cases"
	"AlsaMedic-Api/src/features/quotations/infrastructure/adapters"
	"AlsaMedic-Api/src/features/quotations/infrastructure/controllers"
	"AlsaMedic-Api/src/features/quotations/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterQuotationDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	quotationRepository := adapters.NewPostgreSQL(pool)
	createQuotationUseCase := usecases.NewCreateQuotationUseCase(quotationRepository)
	updateQuotationUseCase := usecases.NewUpdateQuotationUseCase(quotationRepository)
	changeQuotationStatusUseCase := usecases.NewChangeQuotationStatusUseCase(quotationRepository)
	getQuotationByIDUseCase := usecases.NewGetQuotationByIDUseCase(quotationRepository)
	listQuotationsUseCase := usecases.NewListQuotationsUseCase(quotationRepository)
	deleteQuotationUseCase := usecases.NewDeleteQuotationUseCase(quotationRepository)

	routes.RegisterQuotationRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreateQuotationController(createQuotationUseCase),
		controllers.NewListQuotationsController(listQuotationsUseCase),
		controllers.NewGetQuotationByIDController(getQuotationByIDUseCase),
		controllers.NewUpdateQuotationController(updateQuotationUseCase),
		controllers.NewChangeQuotationStatusController(changeQuotationStatusUseCase),
		controllers.NewDeleteQuotationController(deleteQuotationUseCase),
	)
}
