package usecases

import (
	"context"
	"errors"
	"strings"
	"testing"

	"AlsaMedic-Api/src/features/settings/application/dtos/request"
	"AlsaMedic-Api/src/features/settings/domain/entities"
)

type fakeRepository struct {
	saved *entities.Settings
	err   error
}

func (f *fakeRepository) Get(context.Context) (*entities.Settings, error) {
	if f.saved == nil {
		return &entities.Settings{}, f.err
	}
	return f.saved, f.err
}

func (f *fakeRepository) Save(_ context.Context, s *entities.Settings) error {
	if f.err != nil {
		return f.err
	}
	f.saved = s
	return nil
}

func ptr[T any](v T) *T { return &v }

func validRequest() request.SaveSettingsRequest {
	return request.SaveSettingsRequest{
		BusinessName:      ptr("  Alsa Medic "),
		Slogan:            ptr("Soluciones"),
		Phone:             ptr(" 961 000 0000 "),
		RFC:               ptr(" abc010101xyz "),
		Address:           ptr(""),
		Currency:          ptr("MXN"),
		Theme:             ptr("dark"),
		IncomeCategories:  []string{"Ventas", " Servicios ", "ventas"},
		ExpenseCategories: []string{"Nómina"},
	}
}

func TestSaveSettingsCleansValues(t *testing.T) {
	repo := &fakeRepository{}
	if _, err := NewSaveSettingsUseCase(repo).Execute(context.Background(), validRequest()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	s := repo.saved
	if s.BusinessName != "Alsa Medic" || s.Phone != "961 000 0000" || s.RFC != "ABC010101XYZ" {
		t.Errorf("settings = %+v", s)
	}
	// "ventas" repite a "Ventas" sin distinguir mayúsculas; se conserva la primera.
	if len(s.IncomeCategories) != 2 || s.IncomeCategories[0] != "Ventas" || s.IncomeCategories[1] != "Servicios" {
		t.Errorf("income categories = %v", s.IncomeCategories)
	}
}

func TestSaveSettingsValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.SaveSettingsRequest)
		want   error
	}{
		{"sin nombre", func(r *request.SaveSettingsRequest) { r.BusinessName = nil }, ErrMissingFields},
		{"sin tema", func(r *request.SaveSettingsRequest) { r.Theme = nil }, ErrMissingFields},
		{"sin categorías de ingreso", func(r *request.SaveSettingsRequest) { r.IncomeCategories = nil }, ErrMissingFields},
		{"moneda inválida", func(r *request.SaveSettingsRequest) { r.Currency = ptr("JPY") }, ErrInvalidCurrency},
		{"tema inválido", func(r *request.SaveSettingsRequest) { r.Theme = ptr("azul") }, ErrInvalidTheme},
		{"nombre muy largo", func(r *request.SaveSettingsRequest) { r.BusinessName = ptr(strings.Repeat("a", 256)) }, ErrFieldTooLong},
		{"dirección muy larga", func(r *request.SaveSettingsRequest) { r.Address = ptr(strings.Repeat("a", 501)) }, ErrFieldTooLong},
		{"categoría vacía", func(r *request.SaveSettingsRequest) { r.ExpenseCategories = []string{"Renta", "  "} }, ErrCategoryEmpty},
		{"categoría muy larga", func(r *request.SaveSettingsRequest) { r.ExpenseCategories = []string{strings.Repeat("a", 61)} }, ErrCategoryLong},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validRequest()
			tc.mutate(&req)

			if _, err := NewSaveSettingsUseCase(repo).Execute(context.Background(), req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.saved != nil {
				t.Error("must not save invalid settings")
			}
		})
	}
}

func TestSaveSettingsTooManyCategories(t *testing.T) {
	req := validRequest()
	for i := 0; i < 51; i++ {
		req.IncomeCategories = append(req.IncomeCategories, strings.Repeat("c", 3)+string(rune('a'+i%26))+strings.Repeat("x", i))
	}
	if _, err := NewSaveSettingsUseCase(&fakeRepository{}).Execute(context.Background(), req); !errors.Is(err, ErrTooManyCategory) {
		t.Errorf("err = %v", err)
	}
}
