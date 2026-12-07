package routes

import (
	"AlsaMedic-Api/src/features/taxes/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterTaxesRoutes(router *gin.RouterGroup, jwtMiddleware gin.HandlerFunc, getTaxesController *controllers.GetTaxesController) {
	router.GET("/taxes", jwtMiddleware, getTaxesController.Handle)
}
