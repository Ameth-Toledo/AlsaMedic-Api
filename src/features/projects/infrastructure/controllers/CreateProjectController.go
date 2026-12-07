package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/dtos/request"
	"AlsaMedic-Api/src/features/projects/application/use-cases"

	"github.com/gin-gonic/gin"
)

type CreateProjectController struct {
	useCase *usecases.CreateProjectUseCase
}

func NewCreateProjectController(useCase *usecases.CreateProjectUseCase) *CreateProjectController {
	return &CreateProjectController{useCase: useCase}
}

func (c *CreateProjectController) Handle(ctx *gin.Context) {
	var req request.CreateProjectRequest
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
