package realtime

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Dispatcher envía en vivo las notificaciones nuevas después de cada petición que modifica datos
// y termina bien. Los triggers ya las guardaron en la misma transacción, así que aquí solo se reparten.
func Dispatcher(push func(context.Context) error) gin.HandlerFunc {
	var serial sync.Mutex

	return func(ctx *gin.Context) {
		ctx.Next()

		switch ctx.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			return
		}
		if ctx.Writer.Status() >= http.StatusBadRequest {
			return
		}

		go func() {
			serial.Lock()
			defer serial.Unlock()

			background, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := push(background); err != nil {
				log.Printf("notificaciones: no se pudo enviar en vivo: %v", err)
			}
		}()
	}
}

// Sweep revisa cada `interval` si hay notificaciones sin enviar, pero solo mientras haya alguien
// conectado. Cubre las que no nacen de una petición a la API (por ejemplo, un INSERT directo en la base).
// Se evita LISTEN/NOTIFY porque los pooler de conexiones (Supabase) no lo soportan.
func Sweep(ctx context.Context, interval time.Duration, hasClients func() bool, push func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !hasClients() {
				continue
			}
			attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
			if err := push(attempt); err != nil {
				log.Printf("notificaciones: no se pudo revisar pendientes: %v", err)
			}
			cancel()
		}
	}
}
