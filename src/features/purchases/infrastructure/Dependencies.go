package infrastructure

import (
	"AlsaMedic-Api/src/features/purchases/application/use-cases"
	"AlsaMedic-Api/src/features/purchases/infrastructure/adapters"
	"AlsaMedic-Api/src/features/purchases/infrastructure/controllers"
	"AlsaMedic-Api/src/features/purchases/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterPurchaseDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	purchaseRepository := adapters.NewPostgreSQL(pool)

	routes.RegisterPurchaseRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreatePurchaseController(usecases.NewCreatePurchaseUseCase(purchaseRepository)),
		controllers.NewListPurchasesController(usecases.NewListPurchasesUseCase(purchaseRepository)),
		controllers.NewGetPurchaseByIDController(usecases.NewGetPurchaseByIDUseCase(purchaseRepository)),
		controllers.NewDeletePurchaseController(usecases.NewDeletePurchaseUseCase(purchaseRepository)),
		controllers.NewRegisterSupplierPaymentController(usecases.NewRegisterSupplierPaymentUseCase(purchaseRepository)),
		controllers.NewGetSupplierLedgerController(usecases.NewGetSupplierLedgerUseCase(purchaseRepository)),
		controllers.NewDeleteSupplierPaymentController(usecases.NewDeleteSupplierPaymentUseCase(purchaseRepository)),
	)
}
