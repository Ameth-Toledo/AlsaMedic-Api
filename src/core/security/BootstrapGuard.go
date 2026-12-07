package security

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BootstrapGuard permite la petición sin sesión únicamente mientras no exista ningún usuario
// (alta del primer administrador); en cuanto hay uno, exige la sesión de siempre.
// Ante cualquier error al consultar, falla cerrado.
func BootstrapGuard(jwtMiddleware gin.HandlerFunc, usersEmpty func(context.Context) (bool, error)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		empty, err := usersEmpty(ctx.Request.Context())
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "no se pudo verificar el acceso"})
			return
		}
		if empty {
			ctx.Next()
			return
		}

		jwtMiddleware(ctx)
	}
}
