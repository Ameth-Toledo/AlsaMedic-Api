package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/core/security"

	"github.com/gin-gonic/gin"
)

type LogoutController struct {
	jwt *security.JWTManager
}

func NewLogoutController(jwt *security.JWTManager) *LogoutController {
	return &LogoutController{jwt: jwt}
}

// Handle borra la cookie de sesión; es idempotente y no exige estar autenticado.
func (c *LogoutController) Handle(ctx *gin.Context) {
	c.jwt.ClearSessionCookie(ctx)
	ctx.Status(http.StatusNoContent)
}
