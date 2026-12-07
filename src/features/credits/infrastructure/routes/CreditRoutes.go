package routes

import (
	"AlsaMedic-Api/src/features/credits/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

// En las rutas con :id se acepta el id UUID del crédito o su folio (CRED-001).
func RegisterCreditRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createCreditController *controllers.CreateCreditController,
	listCreditsController *controllers.ListCreditsController,
	getCreditByIDController *controllers.GetCreditByIDController,
	deleteCreditController *controllers.DeleteCreditController,
	registerPaymentController *controllers.RegisterCreditPaymentController,
) {
	credits := router.Group("/credits", jwtMiddleware)
	credits.POST("", createCreditController.Handle)
	credits.GET("", listCreditsController.Handle)
	credits.GET("/:id", getCreditByIDController.Handle)
	credits.DELETE("/:id", deleteCreditController.Handle)
	credits.POST("/:id/payments", registerPaymentController.Handle)
}
