package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/request"
	"AlsaMedic-Api/src/features/suppliers/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateSupplierController struct {
	useCase *usecases.UpdateSupplierUseCase
}

func NewUpdateSupplierController(useCase *usecases.UpdateSupplierUseCase) *UpdateSupplierController {
	return &UpdateSupplierController{useCase: useCase}
}

func (c *UpdateSupplierController) Handle(ctx *gin.Context) {
	var req request.UpdateSupplierRequest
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
