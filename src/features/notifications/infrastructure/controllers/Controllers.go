package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/notifications/application/dtos/response"
	"AlsaMedic-Api/src/features/notifications/application/use-cases"
	"AlsaMedic-Api/src/features/notifications/domain"
	"AlsaMedic-Api/src/features/notifications/infrastructure/realtime"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

func handleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, usecases.ErrInvalidID):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrNotificationNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Printf("notificaciones: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno"})
	}
}

func userID(ctx *gin.Context) (string, bool) {
	claims, ok := security.ClaimsFromContext(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "sesión inválida"})
		return "", false
	}

	return claims.UserID, true
}

type ListNotificationsController struct {
	useCase *usecases.ListNotificationsUseCase
}

func NewListNotificationsController(useCase *usecases.ListNotificationsUseCase) *ListNotificationsController {
	return &ListNotificationsController{useCase: useCase}
}

// Handle admite ?unread=true y ?limit=N.
func (c *ListNotificationsController) Handle(ctx *gin.Context) {
	user, ok := userID(ctx)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(ctx.Query("limit"))

	result, err := c.useCase.Execute(ctx.Request.Context(), user, ctx.Query("unread") == "true", limit)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

type MarkNotificationReadController struct {
	useCase *usecases.MarkNotificationReadUseCase
}

func NewMarkNotificationReadController(useCase *usecases.MarkNotificationReadUseCase) *MarkNotificationReadController {
	return &MarkNotificationReadController{useCase: useCase}
}

func (c *MarkNotificationReadController) Handle(ctx *gin.Context) {
	user, ok := userID(ctx)
	if !ok {
		return
	}
	if err := c.useCase.Execute(ctx.Request.Context(), user, ctx.Param("id")); err != nil {
		handleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

type MarkAllNotificationsReadController struct {
	useCase *usecases.MarkAllNotificationsReadUseCase
}

func NewMarkAllNotificationsReadController(useCase *usecases.MarkAllNotificationsReadUseCase) *MarkAllNotificationsReadController {
	return &MarkAllNotificationsReadController{useCase: useCase}
}

func (c *MarkAllNotificationsReadController) Handle(ctx *gin.Context) {
	user, ok := userID(ctx)
	if !ok {
		return
	}
	if err := c.useCase.Execute(ctx.Request.Context(), user); err != nil {
		handleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

type IssueTicketController struct{ tickets *realtime.Tickets }

func NewIssueTicketController(tickets *realtime.Tickets) *IssueTicketController {
	return &IssueTicketController{tickets: tickets}
}

func (c *IssueTicketController) Handle(ctx *gin.Context) {
	user, ok := userID(ctx)
	if !ok {
		return
	}
	code, expires, err := c.tickets.Issue(user)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"ticket": code, "expires_at": expires})
}

type WebSocketController struct {
	hub            *realtime.Hub
	tickets        *realtime.Tickets
	originPatterns []string
}

func NewWebSocketController(hub *realtime.Hub, tickets *realtime.Tickets, allowedOrigins []string) *WebSocketController {
	var patterns []string
	for _, origin := range allowedOrigins {
		if parsed, err := url.Parse(origin); err == nil && parsed.Host != "" {
			patterns = append(patterns, parsed.Host)
		}
	}

	return &WebSocketController{hub: hub, tickets: tickets, originPatterns: patterns}
}

// Handle abre el websocket. La autenticación es el ticket de un solo uso; el Origin se valida al abrir.
func (c *WebSocketController) Handle(ctx *gin.Context) {
	if _, ok := c.tickets.Redeem(ctx.Query("ticket")); !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "ticket inválido o vencido"})
		return
	}

	conn, err := websocket.Accept(ctx.Writer, ctx.Request, &websocket.AcceptOptions{OriginPatterns: c.originPatterns})
	if err != nil {
		return // Accept ya respondió (por ejemplo 403 por Origin no permitido).
	}
	defer func() { _ = conn.CloseNow() }() // el cierre es de mejor esfuerzo: la conexión ya terminó o falló.

	// CloseRead atiende los mensajes de control y cancela el contexto al cerrarse la conexión.
	connCtx := conn.CloseRead(ctx.Request.Context())
	client := c.hub.Register()
	defer c.hub.Unregister(client)

	// Los proxies cierran las conexiones inactivas: un ping periódico las mantiene vivas.
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-connCtx.Done():
			return
		case message, open := <-client.Send:
			if !open {
				_ = conn.Close(websocket.StatusTryAgainLater, "reconectar")
				return
			}
			writeCtx, cancel := withTimeout(connCtx, 5*time.Second)
			err := conn.Write(writeCtx, websocket.MessageText, message)
			cancel()
			if err != nil {
				return
			}
		case <-ping.C:
			pingCtx, cancel := withTimeout(connCtx, 5*time.Second)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

// Message es el sobre que recibe el navegador por el websocket.
func Message(notification response.NotificationResponse) []byte {
	payload, _ := json.Marshal(map[string]any{"type": "notification", "notification": notification})

	return payload
}

func withTimeout(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, d)
}
