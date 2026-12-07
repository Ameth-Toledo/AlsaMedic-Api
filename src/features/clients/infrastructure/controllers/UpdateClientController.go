package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/clients/application/dtos/request"
	"AlsaMedic-Api/src/features/clients/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateClientController struct {
	useCase *usecases.UpdateClientUseCase
}

func NewUpdateClientController(useCase *usecases.UpdateClientUseCase) *UpdateClientController {
	return &UpdateClientController{useCase: useCase}
}

func (c *UpdateClientController) Handle(ctx *gin.Context) {
	var req request.UpdateClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
