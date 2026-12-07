package infrastructure

import (
	"AlsaMedic-Api/src/features/transactions/application/use-cases"
	"AlsaMedic-Api/src/features/transactions/infrastructure/adapters"
	"AlsaMedic-Api/src/features/transactions/infrastructure/controllers"
	"AlsaMedic-Api/src/features/transactions/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterTransactionDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	transactionRepository := adapters.NewPostgreSQL(pool)
	createTransactionUseCase := usecases.NewCreateTransactionUseCase(transactionRepository)
	updateTransactionUseCase := usecases.NewUpdateTransactionUseCase(transactionRepository)
	getTransactionByIDUseCase := usecases.NewGetTransactionByIDUseCase(transactionRepository)
	listTransactionsUseCase := usecases.NewListTransactionsUseCase(transactionRepository)
	listCategoriesUseCase := usecases.NewListCategoriesUseCase(transactionRepository)
	deleteTransactionUseCase := usecases.NewDeleteTransactionUseCase(transactionRepository)

	routes.RegisterTransactionRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreateTransactionController(createTransactionUseCase),
		controllers.NewListTransactionsController(listTransactionsUseCase),
		controllers.NewListCategoriesController(listCategoriesUseCase),
		controllers.NewGetTransactionByIDController(getTransactionByIDUseCase),
		controllers.NewUpdateTransactionController(updateTransactionUseCase),
		controllers.NewDeleteTransactionController(deleteTransactionUseCase),
	)
}
