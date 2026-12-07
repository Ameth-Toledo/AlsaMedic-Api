package routes

import (
	"AlsaMedic-Api/src/features/purchases/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterPurchaseRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createPurchaseController *controllers.CreatePurchaseController,
	listPurchasesController *controllers.ListPurchasesController,
	getPurchaseByIDController *controllers.GetPurchaseByIDController,
	deletePurchaseController *controllers.DeletePurchaseController,
	registerPaymentController *controllers.RegisterSupplierPaymentController,
	getLedgerController *controllers.GetSupplierLedgerController,
	deletePaymentController *controllers.DeleteSupplierPaymentController,
) {
	purchases := router.Group("/purchases", jwtMiddleware)
	purchases.POST("", createPurchaseController.Handle)
	purchases.GET("", listPurchasesController.Handle)
	purchases.GET("/:id", getPurchaseByIDController.Handle)
	purchases.DELETE("/:id", deletePurchaseController.Handle)

	// Estado de cuenta y pagos de un proveedor.
	suppliers := router.Group("/suppliers", jwtMiddleware)
	suppliers.GET("/:id/ledger", getLedgerController.Handle)
	suppliers.POST("/:id/payments", registerPaymentController.Handle)

	router.DELETE("/supplier-payments/:id", jwtMiddleware, deletePaymentController.Handle)
}
