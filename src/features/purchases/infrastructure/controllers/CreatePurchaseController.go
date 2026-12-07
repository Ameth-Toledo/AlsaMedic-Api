package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/purchases/application/dtos/request"
	"AlsaMedic-Api/src/features/purchases/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreatePurchaseController struct {
	useCase *usecases.CreatePurchaseUseCase
}

func NewCreatePurchaseController(useCase *usecases.CreatePurchaseUseCase) *CreatePurchaseController {
	return &CreatePurchaseController{useCase: useCase}
}

func (c *CreatePurchaseController) Handle(ctx *gin.Context) {
	var req request.CreatePurchaseRequest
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
