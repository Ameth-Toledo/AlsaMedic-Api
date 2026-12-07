package infrastructure

import (
	"AlsaMedic-Api/src/features/projects/application/use-cases"
	"AlsaMedic-Api/src/features/projects/infrastructure/adapters"
	"AlsaMedic-Api/src/features/projects/infrastructure/controllers"
	"AlsaMedic-Api/src/features/projects/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterProjectDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	projectRepository := adapters.NewPostgreSQL(pool)
	createProjectUseCase := usecases.NewCreateProjectUseCase(projectRepository)
	updateProjectUseCase := usecases.NewUpdateProjectUseCase(projectRepository)
	getProjectByIDUseCase := usecases.NewGetProjectByIDUseCase(projectRepository)
	listProjectsUseCase := usecases.NewListProjectsUseCase(projectRepository)
	deleteProjectUseCase := usecases.NewDeleteProjectUseCase(projectRepository)

	createProjectController := controllers.NewCreateProjectController(createProjectUseCase)
	updateProjectController := controllers.NewUpdateProjectController(updateProjectUseCase)
	getProjectByIDController := controllers.NewGetProjectByIDController(getProjectByIDUseCase)
	listProjectsController := controllers.NewListProjectsController(listProjectsUseCase)
	deleteProjectController := controllers.NewDeleteProjectController(deleteProjectUseCase)

	routes.RegisterProjectRoutes(
		router,
		jwtMiddleware,
		createProjectController,
		listProjectsController,
		getProjectByIDController,
		updateProjectController,
		deleteProjectController,
	)
}
