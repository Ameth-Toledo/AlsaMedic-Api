package controllers

import (
	"errors"
	"log"
	"net/http"

	"AlsaMedic-Api/src/features/settings/application/use-cases"
	"AlsaMedic-Api/src/features/settings/domain"

	"github.com/gin-gonic/gin"
)

func HandleError(ctx *gin.Context, err error) {
	var categoryErr *domain.CategoryError

	switch {
	case errors.As(err, &categoryErr) && errors.Is(err, domain.ErrCategoryReserved):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "\"" + categoryErr.Name + "\" es una categoría del sistema y no se puede usar"})
	case errors.As(err, &categoryErr) && errors.Is(err, domain.ErrCategoryProtected):
		ctx.JSON(http.StatusConflict, gin.H{"error": "\"" + categoryErr.Name + "\" la usan los cobros y pagos automáticos y no se puede quitar"})
	case errors.As(err, &categoryErr) && errors.Is(err, domain.ErrCategoryInUse):
		ctx.JSON(http.StatusConflict, gin.H{"error": "\"" + categoryErr.Name + "\" tiene movimientos y no se puede quitar"})
	case errors.Is(err, usecases.ErrMissingFields),
		errors.Is(err, usecases.ErrFieldTooLong),
		errors.Is(err, usecases.ErrInvalidCurrency),
		errors.Is(err, usecases.ErrInvalidTheme),
		errors.Is(err, usecases.ErrCategoryEmpty),
		errors.Is(err, usecases.ErrCategoryLong),
		errors.Is(err, usecases.ErrTooManyCategory):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("settings controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}
