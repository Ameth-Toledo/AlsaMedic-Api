package routes

import (
	"AlsaMedic-Api/src/features/transactions/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterTransactionRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createTransactionController *controllers.CreateTransactionController,
	listTransactionsController *controllers.ListTransactionsController,
	listCategoriesController *controllers.ListCategoriesController,
	getTransactionByIDController *controllers.GetTransactionByIDController,
	updateTransactionController *controllers.UpdateTransactionController,
	deleteTransactionController *controllers.DeleteTransactionController,
) {
	transactions := router.Group("/transactions", jwtMiddleware)
	transactions.POST("", createTransactionController.Handle)
	transactions.GET("", listTransactionsController.Handle)
	transactions.GET("/categories", listCategoriesController.Handle)
	transactions.GET("/:id", getTransactionByIDController.Handle)
	transactions.PUT("/:id", updateTransactionController.Handle)
	transactions.DELETE("/:id", deleteTransactionController.Handle)
}
