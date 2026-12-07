package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/settings/application/dtos/response"
	"AlsaMedic-Api/src/features/settings/domain"
)

type GetSettingsUseCase struct {
	repo domain.ISettingsRepository
}

func NewGetSettingsUseCase(repo domain.ISettingsRepository) *GetSettingsUseCase {
	return &GetSettingsUseCase{repo: repo}
}

func (uc *GetSettingsUseCase) Execute(ctx context.Context) (*response.SettingsResponse, error) {
	settings, err := uc.repo.Get(ctx)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(settings)
	return &result, nil
}
