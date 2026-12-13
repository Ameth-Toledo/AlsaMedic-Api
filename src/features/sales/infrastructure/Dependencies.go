package infrastructure

import (
	"AlsaMedic-Api/src/features/sales/application/use-cases"
	"AlsaMedic-Api/src/features/sales/infrastructure/adapters"
	"AlsaMedic-Api/src/features/sales/infrastructure/controllers"
	"AlsaMedic-Api/src/features/sales/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterSaleDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	saleRepository := adapters.NewPostgreSQL(pool)
	createSaleUseCase := usecases.NewCreateSaleUseCase(saleRepository)
	convertQuotationUseCase := usecases.NewConvertQuotationUseCase(saleRepository)
	listSalesUseCase := usecases.NewListSalesUseCase(saleRepository)
	getSaleByIDUseCase := usecases.NewGetSaleByIDUseCase(saleRepository)
	updateSaleUseCase := usecases.NewUpdateSaleUseCase(saleRepository)
	deleteSaleUseCase := usecases.NewDeleteSaleUseCase(saleRepository)
	registerPaymentUseCase := usecases.NewRegisterPaymentUseCase(saleRepository)
	updatePaymentUseCase := usecases.NewUpdatePaymentUseCase(saleRepository)
	registerCreditNoteUseCase := usecases.NewRegisterCreditNoteUseCase(saleRepository)

	routes.RegisterSaleRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreateSaleController(createSaleUseCase),
		controllers.NewConvertQuotationController(convertQuotationUseCase),
		controllers.NewListSalesController(listSalesUseCase),
		controllers.NewGetSaleByIDController(getSaleByIDUseCase),
		controllers.NewUpdateSaleController(updateSaleUseCase),
		controllers.NewDeleteSaleController(deleteSaleUseCase),
		controllers.NewRegisterPaymentController(registerPaymentUseCase),
		controllers.NewUpdatePaymentController(updatePaymentUseCase),
		controllers.NewRegisterCreditNoteController(registerCreditNoteUseCase),
	)
}
