package routes

import (
	"AlsaMedic-Api/src/features/suppliers/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterSupplierRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createSupplierController *controllers.CreateSupplierController,
	listSuppliersController *controllers.ListSuppliersController,
	getSupplierByIDController *controllers.GetSupplierByIDController,
	updateSupplierController *controllers.UpdateSupplierController,
	deleteSupplierController *controllers.DeleteSupplierController,
) {
	suppliers := router.Group("/suppliers", jwtMiddleware)
	suppliers.POST("", createSupplierController.Handle)
	suppliers.GET("", listSuppliersController.Handle)
	suppliers.GET("/:id", getSupplierByIDController.Handle)
	suppliers.PUT("/:id", updateSupplierController.Handle)
	suppliers.DELETE("/:id", deleteSupplierController.Handle)
}
