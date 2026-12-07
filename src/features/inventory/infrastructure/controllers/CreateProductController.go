package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateProductController struct {
	useCase *usecases.CreateProductUseCase
}

func NewCreateProductController(useCase *usecases.CreateProductUseCase) *CreateProductController {
	return &CreateProductController{useCase: useCase}
}

func (c *CreateProductController) Handle(ctx *gin.Context) {
	var req request.CreateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
