package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/projects/application/dtos/request"
	"AlsaMedic-Api/src/features/projects/application/use-cases"

	"github.com/gin-gonic/gin"
)

type UpdateProjectController struct {
	useCase *usecases.UpdateProjectUseCase
}

func NewUpdateProjectController(useCase *usecases.UpdateProjectUseCase) *UpdateProjectController {
	return &UpdateProjectController{useCase: useCase}
}

func (c *UpdateProjectController) Handle(ctx *gin.Context) {
	var req request.UpdateProjectRequest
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
