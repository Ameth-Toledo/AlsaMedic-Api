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
