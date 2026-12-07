package routes

import (
	"AlsaMedic-Api/src/features/inventory/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterInventoryRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createProductController *controllers.CreateProductController,
	listProductsController *controllers.ListProductsController,
	getProductByIDController *controllers.GetProductByIDController,
	updateProductController *controllers.UpdateProductController,
	deleteProductController *controllers.DeleteProductController,
	registerMovementController *controllers.RegisterMovementController,
	listMovementsController *controllers.ListMovementsController,
) {
	inventory := router.Group("/inventory", jwtMiddleware)
	inventory.POST("/products", createProductController.Handle)
	inventory.GET("/products", listProductsController.Handle)
	inventory.GET("/products/:id", getProductByIDController.Handle)
	inventory.PUT("/products/:id", updateProductController.Handle)
	inventory.DELETE("/products/:id", deleteProductController.Handle)
	inventory.POST("/products/:id/movements", registerMovementController.Handle)
	inventory.GET("/movements", listMovementsController.Handle)
}
