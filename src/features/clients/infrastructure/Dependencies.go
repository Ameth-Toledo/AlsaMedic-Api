package infrastructure

import (
	"AlsaMedic-Api/src/features/clients/application/use-cases"
	"AlsaMedic-Api/src/features/clients/infrastructure/adapters"
	"AlsaMedic-Api/src/features/clients/infrastructure/controllers"
	"AlsaMedic-Api/src/features/clients/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterClientDependencies(router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc) {
	clientRepository := adapters.NewPostgreSQL(pool)
	createClientUseCase := usecases.NewCreateClientUseCase(clientRepository)
	updateClientUseCase := usecases.NewUpdateClientUseCase(clientRepository)
	getClientByIDUseCase := usecases.NewGetClientByIDUseCase(clientRepository)
	listClientsUseCase := usecases.NewListClientsUseCase(clientRepository)
	deleteClientUseCase := usecases.NewDeleteClientUseCase(clientRepository)

	createClientController := controllers.NewCreateClientController(createClientUseCase)
	updateClientController := controllers.NewUpdateClientController(updateClientUseCase)
	getClientByIDController := controllers.NewGetClientByIDController(getClientByIDUseCase)
	listClientsController := controllers.NewListClientsController(listClientsUseCase)
	deleteClientController := controllers.NewDeleteClientController(deleteClientUseCase)

	routes.RegisterClientRoutes(
		router,
		jwtMiddleware,
		createClientController,
		listClientsController,
		getClientByIDController,
		updateClientController,
		deleteClientController,
	)
}
