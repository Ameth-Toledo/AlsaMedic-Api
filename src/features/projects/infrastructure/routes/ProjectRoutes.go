package routes

import (
	"AlsaMedic-Api/src/features/projects/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterProjectRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	createProjectController *controllers.CreateProjectController,
	listProjectsController *controllers.ListProjectsController,
	getProjectByIDController *controllers.GetProjectByIDController,
	updateProjectController *controllers.UpdateProjectController,
	deleteProjectController *controllers.DeleteProjectController,
) {
	projects := router.Group("/projects", jwtMiddleware)
	projects.POST("", createProjectController.Handle)
	projects.GET("", listProjectsController.Handle)
	projects.GET("/:id", getProjectByIDController.Handle)
	projects.PUT("/:id", updateProjectController.Handle)
	projects.DELETE("/:id", deleteProjectController.Handle)
}
