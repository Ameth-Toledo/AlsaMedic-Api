package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/settings/application/dtos/request"
	"AlsaMedic-Api/src/features/settings/application/use-cases"

	"github.com/gin-gonic/gin"
)

type SaveSettingsController struct {
	useCase *usecases.SaveSettingsUseCase
}

func NewSaveSettingsController(useCase *usecases.SaveSettingsUseCase) *SaveSettingsController {
	return &SaveSettingsController{useCase: useCase}
}

func (c *SaveSettingsController) Handle(ctx *gin.Context) {
	var req request.SaveSettingsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo de la solicitud inválido"})
		return
	}

	result, err := c.useCase.Execute(ctx.Request.Context(), req)
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
