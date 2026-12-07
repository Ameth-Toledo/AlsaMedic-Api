package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type RegisterMovementController struct {
	useCase *usecases.RegisterMovementUseCase
}

func NewRegisterMovementController(useCase *usecases.RegisterMovementUseCase) *RegisterMovementController {
	return &RegisterMovementController{useCase: useCase}
}

func (c *RegisterMovementController) Handle(ctx *gin.Context) {
	var req request.RegisterMovementRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
