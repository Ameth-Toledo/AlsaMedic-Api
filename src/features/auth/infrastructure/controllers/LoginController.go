package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/use-cases"

	"github.com/gin-gonic/gin"
)

type LoginController struct {
	useCase *usecases.LoginUseCase
	jwt     *security.JWTManager
}

func NewLoginController(useCase *usecases.LoginUseCase, jwt *security.JWTManager) *LoginController {
	return &LoginController{useCase: useCase, jwt: jwt}
}

func (c *LoginController) Handle(ctx *gin.Context) {
	var req request.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	// La cookie HttpOnly es la vía segura; el token en el cuerpo se conserva mientras el frontend migra.
	c.jwt.SetSessionCookie(ctx, result.Token, result.ExpiresAt)
	ctx.JSON(http.StatusOK, result)
}
