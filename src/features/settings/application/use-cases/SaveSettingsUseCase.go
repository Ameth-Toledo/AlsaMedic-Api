package usecases

import (
	"context"
	"strings"
	"unicode/utf8"

	"AlsaMedic-Api/src/features/settings/application/dtos/request"
	"AlsaMedic-Api/src/features/settings/application/dtos/response"
	"AlsaMedic-Api/src/features/settings/domain"
	"AlsaMedic-Api/src/features/settings/domain/entities"
)

const (
	maxTextLength     = 255
	maxAddressLength  = 500
	maxCategoryLength = 60
	maxCategories     = 50
)

type SaveSettingsUseCase struct {
	repo domain.ISettingsRepository
}

func NewSaveSettingsUseCase(repo domain.ISettingsRepository) *SaveSettingsUseCase {
	return &SaveSettingsUseCase{repo: repo}
}

func (uc *SaveSettingsUseCase) Execute(ctx context.Context, req request.SaveSettingsRequest) (*response.SettingsResponse, error) {
	settings, err := buildSettings(req)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, settings); err != nil {
		return nil, err
	}

	saved, err := uc.repo.Get(ctx)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(saved)
	return &result, nil
}

func buildSettings(req request.SaveSettingsRequest) (*entities.Settings, error) {
	if req.BusinessName == nil || req.Slogan == nil || req.Phone == nil || req.RFC == nil ||
		req.Address == nil || req.Currency == nil || req.Theme == nil ||
		req.IncomeCategories == nil || req.ExpenseCategories == nil {
		return nil, ErrMissingFields
	}

	settings := &entities.Settings{
		BusinessName: strings.TrimSpace(*req.BusinessName),
		Slogan:       strings.TrimSpace(*req.Slogan),
		Phone:        strings.TrimSpace(*req.Phone),
		RFC:          strings.ToUpper(strings.TrimSpace(*req.RFC)),
		Address:      strings.TrimSpace(*req.Address),
		Currency:     strings.TrimSpace(*req.Currency),
		Theme:        strings.TrimSpace(*req.Theme),
	}

	for _, value := range []string{settings.BusinessName, settings.Slogan, settings.Phone, settings.RFC} {
		if utf8.RuneCountInString(value) > maxTextLength {
			return nil, ErrFieldTooLong
		}
	}
	if utf8.RuneCountInString(settings.Address) > maxAddressLength {
		return nil, ErrFieldTooLong
	}

	switch settings.Currency {
	case "MXN", "USD", "EUR":
	default:
		return nil, ErrInvalidCurrency
	}

	switch settings.Theme {
	case "dark", "light":
	default:
		return nil, ErrInvalidTheme
	}

	var err error
	if settings.IncomeCategories, err = cleanCategories(req.IncomeCategories); err != nil {
		return nil, err
	}
	if settings.ExpenseCategories, err = cleanCategories(req.ExpenseCategories); err != nil {
		return nil, err
	}

	return settings, nil
}

// cleanCategories recorta los nombres y quita repetidos sin distinguir mayúsculas.
func cleanCategories(names []string) ([]string, error) {
	seen := make(map[string]bool, len(names))
	clean := make([]string, 0, len(names))

	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil, ErrCategoryEmpty
		}
		if utf8.RuneCountInString(name) > maxCategoryLength {
			return nil, ErrCategoryLong
		}

		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		clean = append(clean, name)
	}

	if len(clean) > maxCategories {
		return nil, ErrTooManyCategory
	}

	return clean, nil
}
