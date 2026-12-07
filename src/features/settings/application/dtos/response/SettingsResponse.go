package response

import (
	"time"

	"AlsaMedic-Api/src/features/settings/domain/entities"
)

type SettingsResponse struct {
	BusinessName      string    `json:"business_name"`
	Slogan            string    `json:"slogan"`
	Phone             string    `json:"phone"`
	RFC               string    `json:"rfc"`
	Address           string    `json:"address"`
	Currency          string    `json:"currency"`
	Theme             string    `json:"theme"`
	IncomeCategories  []string  `json:"income_categories"`
	ExpenseCategories []string  `json:"expense_categories"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func FromEntity(settings *entities.Settings) SettingsResponse {
	income, expense := settings.IncomeCategories, settings.ExpenseCategories
	if income == nil {
		income = []string{}
	}
	if expense == nil {
		expense = []string{}
	}

	return SettingsResponse{
		BusinessName:      settings.BusinessName,
		Slogan:            settings.Slogan,
		Phone:             settings.Phone,
		RFC:               settings.RFC,
		Address:           settings.Address,
		Currency:          settings.Currency,
		Theme:             settings.Theme,
		IncomeCategories:  income,
		ExpenseCategories: expense,
		UpdatedAt:         settings.UpdatedAt,
	}
}
