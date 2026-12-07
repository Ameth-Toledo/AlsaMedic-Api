package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateProductController struct {
	useCase *usecases.UpdateProductUseCase
}

func NewUpdateProductController(useCase *usecases.UpdateProductUseCase) *UpdateProductController {
	return &UpdateProductController{useCase: useCase}
}

func (c *UpdateProductController) Handle(ctx *gin.Context) {
	var req request.UpdateProductRequest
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
