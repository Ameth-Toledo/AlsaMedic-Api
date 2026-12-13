package routes

import (
	"AlsaMedic-Api/src/features/sales/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

// En las rutas con :id se acepta el id UUID de la venta o su folio (VTA-0001).
func RegisterSaleRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createSaleController *controllers.CreateSaleController,
	convertQuotationController *controllers.ConvertQuotationController,
	listSalesController *controllers.ListSalesController,
	getSaleByIDController *controllers.GetSaleByIDController,
	updateSaleController *controllers.UpdateSaleController,
	deleteSaleController *controllers.DeleteSaleController,
	registerPaymentController *controllers.RegisterPaymentController,
	updatePaymentController *controllers.UpdatePaymentController,
	registerCreditNoteController *controllers.RegisterCreditNoteController,
) {
	sales := router.Group("/sales", jwtMiddleware)
	sales.POST("", createSaleController.Handle)
	sales.POST("/from-quotation", convertQuotationController.Handle)
	sales.GET("", listSalesController.Handle)
	sales.GET("/:id", getSaleByIDController.Handle)
	sales.PUT("/:id", updateSaleController.Handle)
	sales.DELETE("/:id", deleteSaleController.Handle)
	sales.POST("/:id/payments", registerPaymentController.Handle)
	sales.PUT("/:id/payments/:paymentId", updatePaymentController.Handle)
	sales.POST("/:id/credit-notes", registerCreditNoteController.Handle)
}
