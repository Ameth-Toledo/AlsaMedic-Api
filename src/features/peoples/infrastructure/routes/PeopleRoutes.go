package routes

import (
	"AlsaMedic-Api/src/features/peoples/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterPeopleRoutes(
	router *gin.RouterGroup,
	createPeopleController *controllers.CreatePeopleController,
	listPeopleController *controllers.ListPeopleController,
	getPeopleByIDController *controllers.GetPeopleByIDController,
	updatePeopleController *controllers.UpdatePeopleController,
	deletePeopleController *controllers.DeletePeopleController,
	jwtMiddleware gin.HandlerFunc,
	createGuard gin.HandlerFunc,
) {
	peoples := router.Group("/peoples")
	// Crear personas solo se abre sin sesión para dar de alta al primer administrador.
	peoples.POST("", createGuard, createPeopleController.Handle)
	peoples.GET("", jwtMiddleware, listPeopleController.Handle)
	peoples.GET("/:id", jwtMiddleware, getPeopleByIDController.Handle)
	peoples.PUT("/:id", jwtMiddleware, updatePeopleController.Handle)
	peoples.DELETE("/:id", jwtMiddleware, deletePeopleController.Handle)
}
