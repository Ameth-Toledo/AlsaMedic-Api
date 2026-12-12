package controllers

import (
	"errors"
	"io"
	"log"
	"net/http"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/migrations/application/dtos/request"
	"AlsaMedic-Api/src/features/migrations/application/use-cases"

	"github.com/gin-gonic/gin"
)

// maxUpload limita el respaldo a 10 MB (el real pesa unas decenas de KB).
const maxUpload = 10 << 20

type ImportLegacyBackupController struct {
	useCase *usecases.ImportLegacyBackupUseCase
}

func NewImportLegacyBackupController(useCase *usecases.ImportLegacyBackupUseCase) *ImportLegacyBackupController {
	return &ImportLegacyBackupController{useCase: useCase}
}

func (c *ImportLegacyBackupController) Handle(ctx *gin.Context) {
	var query request.ImportLegacyBackupQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parámetros inválidos: dry_run y replace son true o false"})
		return
	}

	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxUpload+(1<<20))
	header, err := ctx.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "el archivo pesa más de 10 MB"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "sube el respaldo .json en el campo \"file\" (multipart/form-data, máximo 10 MB)"})
		return
	}
	if header.Size > maxUpload {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el archivo pesa más de 10 MB"})
		return
	}

	file, err := header.Open()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no se pudo leer el archivo"})
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxUpload+1))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no se pudo leer el archivo"})
		return
	}

	// Quien migra queda en la bitácora del servidor: la ruta puede borrar los datos del negocio.
	user := "desconocido"
	if claims, ok := security.ClaimsFromContext(ctx); ok {
		user = claims.UserID
	}
	result, err := c.useCase.Execute(ctx.Request.Context(), data, query)
	if err != nil {
		log.Printf("migraciones: usuario=%s dry_run=%t replace=%t rechazada: %v", user, query.DryRun, query.Replace, err)
		HandleError(ctx, err)
		return
	}
	log.Printf("migraciones: usuario=%s dry_run=%t replace=%t importada=%t reemplazó=%t", user, query.DryRun, query.Replace, result.Imported, result.Replaced)

	status := http.StatusCreated
	if result.DryRun {
		status = http.StatusOK
	}
	ctx.JSON(status, result)
}
