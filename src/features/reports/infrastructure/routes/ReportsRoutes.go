package routes

import (
	"AlsaMedic-Api/src/features/reports/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterReportsRoutes(router *gin.RouterGroup, jwtMiddleware gin.HandlerFunc, getReportsController *controllers.GetReportsController) {
	router.GET("/reports", jwtMiddleware, getReportsController.Handle)
}
