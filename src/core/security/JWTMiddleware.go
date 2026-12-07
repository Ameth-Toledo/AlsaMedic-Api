package security

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "auth.claims"

func JWTMiddleware(manager *JWTManager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := ""
		parts := strings.SplitN(ctx.GetHeader("Authorization"), " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			token = strings.TrimSpace(parts[1])
		}

		// Sin Bearer se usa la cookie HttpOnly; entonces las peticiones que modifican datos
		// deben venir de un origen permitido, porque el navegador adjunta la cookie solo.
		if token == "" {
			if cookie, err := ctx.Cookie(SessionCookieName); err == nil {
				token = strings.TrimSpace(cookie)
				if token != "" && !manager.originAllowed(ctx) {
					ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "origen no permitido"})
					return
				}
			}
		}

		if token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token de autenticación requerido"})
			return
		}

		claims, err := manager.Parse(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o expirado"})
			return
		}

		ctx.Set(claimsContextKey, claims)
		ctx.Next()
	}
}

func ClaimsFromContext(ctx *gin.Context) (*Claims, bool) {
	value, exists := ctx.Get(claimsContextKey)
	if !exists {
		return nil, false
	}

	claims, ok := value.(*Claims)
	return claims, ok
}
