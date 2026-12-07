package infrastructure

import (
	"AlsaMedic-Api/src/features/inventory/application/use-cases"
	"AlsaMedic-Api/src/features/inventory/infrastructure/adapters"
	"AlsaMedic-Api/src/features/inventory/infrastructure/controllers"
	"AlsaMedic-Api/src/features/inventory/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterInventoryDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	inventoryRepository := adapters.NewPostgreSQL(pool)
	createProductUseCase := usecases.NewCreateProductUseCase(inventoryRepository)
	updateProductUseCase := usecases.NewUpdateProductUseCase(inventoryRepository)
	getProductByIDUseCase := usecases.NewGetProductByIDUseCase(inventoryRepository)
	listProductsUseCase := usecases.NewListProductsUseCase(inventoryRepository)
	deleteProductUseCase := usecases.NewDeleteProductUseCase(inventoryRepository)
	registerMovementUseCase := usecases.NewRegisterMovementUseCase(inventoryRepository)
	listMovementsUseCase := usecases.NewListMovementsUseCase(inventoryRepository)

	routes.RegisterInventoryRoutes(
		router,
		jwtMiddleware,
		controllers.NewCreateProductController(createProductUseCase),
		controllers.NewListProductsController(listProductsUseCase),
		controllers.NewGetProductByIDController(getProductByIDUseCase),
		controllers.NewUpdateProductController(updateProductUseCase),
		controllers.NewDeleteProductController(deleteProductUseCase),
		controllers.NewRegisterMovementController(registerMovementUseCase),
		controllers.NewListMovementsController(listMovementsUseCase),
	)
}
