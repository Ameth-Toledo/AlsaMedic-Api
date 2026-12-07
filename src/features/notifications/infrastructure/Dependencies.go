package infrastructure

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/notifications/application/dtos/response"
	"AlsaMedic-Api/src/features/notifications/application/use-cases"
	"AlsaMedic-Api/src/features/notifications/infrastructure/adapters"
	"AlsaMedic-Api/src/features/notifications/infrastructure/controllers"
	"AlsaMedic-Api/src/features/notifications/infrastructure/realtime"
	"AlsaMedic-Api/src/features/notifications/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterNotificationDependencies debe llamarse ANTES de registrar los demás módulos: instala en el
// grupo el middleware que reparte las notificaciones en vivo, y Gin solo lo aplica a rutas posteriores.
func RegisterNotificationDependencies(ctx context.Context, router *gin.RouterGroup, pool *pgxpool.Pool, jwtMiddleware gin.HandlerFunc, allowedOrigins []string) {
	repository := adapters.NewPostgreSQL(pool)
	hub := realtime.NewHub()
	tickets := realtime.NewTickets()

	push := usecases.NewPushPendingUseCase(repository, func(notification response.NotificationResponse) {
		hub.Broadcast(controllers.Message(notification))
	})
	router.Use(realtime.Dispatcher(push.Execute))
	go realtime.Sweep(ctx, 3*time.Second, func() bool { return hub.Count() > 0 }, push.Execute)

	routes.RegisterNotificationRoutes(
		router,
		jwtMiddleware,
		controllers.NewListNotificationsController(usecases.NewListNotificationsUseCase(repository)),
		controllers.NewMarkNotificationReadController(usecases.NewMarkNotificationReadUseCase(repository)),
		controllers.NewMarkAllNotificationsReadController(usecases.NewMarkAllNotificationsReadUseCase(repository)),
		controllers.NewIssueTicketController(tickets),
		controllers.NewWebSocketController(hub, tickets, allowedOrigins),
	)
}
