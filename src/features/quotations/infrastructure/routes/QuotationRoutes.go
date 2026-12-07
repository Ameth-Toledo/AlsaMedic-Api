package routes

import (
	"AlsaMedic-Api/src/features/quotations/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterQuotationRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createQuotationController *controllers.CreateQuotationController,
	listQuotationsController *controllers.ListQuotationsController,
	getQuotationByIDController *controllers.GetQuotationByIDController,
	updateQuotationController *controllers.UpdateQuotationController,
	changeQuotationStatusController *controllers.ChangeQuotationStatusController,
	deleteQuotationController *controllers.DeleteQuotationController,
) {
	quotations := router.Group("/quotations", jwtMiddleware)
	quotations.POST("", createQuotationController.Handle)
	quotations.GET("", listQuotationsController.Handle)
	quotations.GET("/:id", getQuotationByIDController.Handle)
	quotations.PUT("/:id", updateQuotationController.Handle)
	quotations.PATCH("/:id/status", changeQuotationStatusController.Handle)
	quotations.DELETE("/:id", deleteQuotationController.Handle)
}
