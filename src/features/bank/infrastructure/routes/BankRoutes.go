package routes

import (
	"AlsaMedic-Api/src/features/bank/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterBankRoutes(router *gin.RouterGroup, jwtMiddleware gin.HandlerFunc, getBankController *controllers.GetBankController) {
	router.GET("/bank", jwtMiddleware, getBankController.Handle)
}
