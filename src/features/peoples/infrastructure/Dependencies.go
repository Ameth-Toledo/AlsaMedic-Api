package infrastructure

import (
	"AlsaMedic-Api/src/features/peoples/application/use-cases"
	"AlsaMedic-Api/src/features/peoples/infrastructure/adapters"
	"AlsaMedic-Api/src/features/peoples/infrastructure/controllers"
	"AlsaMedic-Api/src/features/peoples/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterPeopleDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc, createGuard gin.HandlerFunc) {
	peopleRepository := adapters.NewPostgreSQL(pool)
	createPeopleUseCase := usecases.NewCreatePeopleUseCase(peopleRepository)
	updatePeopleUseCase := usecases.NewUpdatePeopleUseCase(peopleRepository)
	getPeopleByIDUseCase := usecases.NewGetPeopleByIDUseCase(peopleRepository)
	listPeopleUseCase := usecases.NewListPeopleUseCase(peopleRepository)
	deletePeopleUseCase := usecases.NewDeletePeopleUseCase(peopleRepository)

	createPeopleController := controllers.NewCreatePeopleController(createPeopleUseCase)
	updatePeopleController := controllers.NewUpdatePeopleController(updatePeopleUseCase)
	getPeopleByIDController := controllers.NewGetPeopleByIDController(getPeopleByIDUseCase)
	listPeopleController := controllers.NewListPeopleController(listPeopleUseCase)
	deletePeopleController := controllers.NewDeletePeopleController(deletePeopleUseCase)

	routes.RegisterPeopleRoutes(
		router,
		createPeopleController,
		listPeopleController,
		getPeopleByIDController,
		updatePeopleController,
		deletePeopleController,
		jwtMiddleware,
		createGuard,
	)
}
