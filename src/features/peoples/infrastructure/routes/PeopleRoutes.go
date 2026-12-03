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
) {
	peoples := router.Group("/peoples")
	peoples.POST("", createPeopleController.Handle)
	peoples.GET("", listPeopleController.Handle)
	peoples.GET("/:id", getPeopleByIDController.Handle)
	peoples.PUT("/:id", updatePeopleController.Handle)
	peoples.DELETE("/:id", deletePeopleController.Handle)
}
