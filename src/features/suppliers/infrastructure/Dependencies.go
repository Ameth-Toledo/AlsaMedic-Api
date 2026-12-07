package infrastructure

import (
	"AlsaMedic-Api/src/features/suppliers/application/use-cases"
	"AlsaMedic-Api/src/features/suppliers/infrastructure/adapters"
	"AlsaMedic-Api/src/features/suppliers/infrastructure/controllers"
	"AlsaMedic-Api/src/features/suppliers/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterSupplierDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	supplierRepository := adapters.NewPostgreSQL(pool)
	createSupplierUseCase := usecases.NewCreateSupplierUseCase(supplierRepository)
	updateSupplierUseCase := usecases.NewUpdateSupplierUseCase(supplierRepository)
	getSupplierByIDUseCase := usecases.NewGetSupplierByIDUseCase(supplierRepository)
	listSuppliersUseCase := usecases.NewListSuppliersUseCase(supplierRepository)
	deleteSupplierUseCase := usecases.NewDeleteSupplierUseCase(supplierRepository)

	createSupplierController := controllers.NewCreateSupplierController(createSupplierUseCase)
	updateSupplierController := controllers.NewUpdateSupplierController(updateSupplierUseCase)
	getSupplierByIDController := controllers.NewGetSupplierByIDController(getSupplierByIDUseCase)
	listSuppliersController := controllers.NewListSuppliersController(listSuppliersUseCase)
	deleteSupplierController := controllers.NewDeleteSupplierController(deleteSupplierUseCase)

	routes.RegisterSupplierRoutes(
		router,
		jwtMiddleware,
		createSupplierController,
		listSuppliersController,
		getSupplierByIDController,
		updateSupplierController,
		deleteSupplierController,
	)
}
