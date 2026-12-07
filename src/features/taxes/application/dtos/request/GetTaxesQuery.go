package request

// GetTaxesQuery: period es historic (por defecto), month o year; today fija el "hoy" del cliente.
type GetTaxesQuery struct {
	Period string `form:"period"`
	Today  string `form:"today"`
}
