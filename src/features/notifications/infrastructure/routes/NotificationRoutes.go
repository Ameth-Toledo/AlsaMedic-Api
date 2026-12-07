package routes

import (
	"AlsaMedic-Api/src/features/notifications/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterNotificationRoutes(
	router *gin.RouterGroup,
	jwtMiddleware gin.HandlerFunc,
	list *controllers.ListNotificationsController,
	markRead *controllers.MarkNotificationReadController,
	markAllRead *controllers.MarkAllNotificationsReadController,
	issueTicket *controllers.IssueTicketController,
	webSocket *controllers.WebSocketController,
) {
	notifications := router.Group("/notifications", jwtMiddleware)
	notifications.GET("", list.Handle)
	notifications.POST("/read-all", markAllRead.Handle)
	notifications.POST("/:id/read", markRead.Handle)

	router.POST("/ws/ticket", jwtMiddleware, issueTicket.Handle)
	// Sin JWT: la autenticación del websocket es el ticket de un solo uso.
	router.GET("/ws", webSocket.Handle)
}
