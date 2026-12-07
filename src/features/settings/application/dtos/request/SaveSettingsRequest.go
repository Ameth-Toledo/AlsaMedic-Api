package request

// SaveSettingsRequest reemplaza toda la configuración: todos los campos son obligatorios
// para que un cuerpo incompleto no borre datos por accidente.
type SaveSettingsRequest struct {
	BusinessName      *string  `json:"business_name"`
	Slogan            *string  `json:"slogan"`
	Phone             *string  `json:"phone"`
	RFC               *string  `json:"rfc"`
	Address           *string  `json:"address"`
	Currency          *string  `json:"currency"`
	Theme             *string  `json:"theme"`
	IncomeCategories  []string `json:"income_categories"`
	ExpenseCategories []string `json:"expense_categories"`
}
