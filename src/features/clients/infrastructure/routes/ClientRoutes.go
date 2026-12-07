package routes

import (
	"AlsaMedic-Api/src/features/clients/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterClientRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createClientController *controllers.CreateClientController,
	listClientsController *controllers.ListClientsController,
	getClientByIDController *controllers.GetClientByIDController,
	updateClientController *controllers.UpdateClientController,
	deleteClientController *controllers.DeleteClientController,
) {
	clients := router.Group("/clients", jwtMiddleware)
	clients.POST("", createClientController.Handle)
	clients.GET("", listClientsController.Handle)
	clients.GET("/:id", getClientByIDController.Handle)
	clients.PUT("/:id", updateClientController.Handle)
	clients.DELETE("/:id", deleteClientController.Handle)
}
