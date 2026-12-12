package response

import "AlsaMedic-Api/src/features/migrations/domain/entities"

type CountResponse struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type MigrationResponse struct {
	// DryRun: solo se revisó el archivo, no se guardó nada.
	DryRun bool `json:"dry_run"`
	// Imported: los datos quedaron guardados en la base.
	Imported bool `json:"imported"`
	// ExistingData: la base ya tenía datos del negocio antes de esta petición.
	ExistingData bool `json:"existing_data"`
	// Replaced: se borraron esos datos para cargar los del respaldo.
	Replaced bool `json:"replaced"`
	// Counts es lo que se migró (o se migraría) de cada tipo.
	Counts []CountResponse `json:"counts"`
	// Cleanups son las correcciones automáticas de la limpieza, con cuántas veces se aplicaron.
	Cleanups []CountResponse `json:"cleanups"`
	// Warnings son cosas que conviene revisar a mano.
	Warnings []string `json:"warnings"`
}

func counts(items []entities.Count) []CountResponse {
	result := make([]CountResponse, 0, len(items))
	for _, item := range items {
		result = append(result, CountResponse{Label: item.Label, Count: item.Count})
	}

	return result
}

func FromReport(report entities.Report) MigrationResponse {
	warnings := report.Warnings
	if warnings == nil {
		warnings = []string{}
	}

	return MigrationResponse{Counts: counts(report.Counts), Cleanups: counts(report.Cleanups), Warnings: warnings}
}
