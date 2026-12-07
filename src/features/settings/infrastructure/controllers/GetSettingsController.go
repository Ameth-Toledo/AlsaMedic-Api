package controllers

import (
	"net/http"

	"AlsaMedic-Api/src/features/settings/application/use-cases"

	"github.com/gin-gonic/gin"
)

type GetSettingsController struct {
	useCase *usecases.GetSettingsUseCase
}

func NewGetSettingsController(useCase *usecases.GetSettingsUseCase) *GetSettingsController {
	return &GetSettingsController{useCase: useCase}
}

func (c *GetSettingsController) Handle(ctx *gin.Context) {
	result, err := c.useCase.Execute(ctx.Request.Context())
	if err != nil {
		HandleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
