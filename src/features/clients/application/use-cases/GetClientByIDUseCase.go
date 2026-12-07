package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/clients/application/dtos/response"
	"AlsaMedic-Api/src/features/clients/domain"
)

type GetClientByIDUseCase struct {
	repo domain.IClientsRepository
}

func NewGetClientByIDUseCase(repo domain.IClientsRepository) *GetClientByIDUseCase {
	return &GetClientByIDUseCase{repo: repo}
}

func (uc *GetClientByIDUseCase) Execute(ctx context.Context, id string) (*response.ClientResponse, error) {
	client, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(client)
	return &result, nil
}
