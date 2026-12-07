package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/clients/application/dtos/response"
	"AlsaMedic-Api/src/features/clients/domain"
)

type ListClientsUseCase struct {
	repo domain.IClientsRepository
}

func NewListClientsUseCase(repo domain.IClientsRepository) *ListClientsUseCase {
	return &ListClientsUseCase{repo: repo}
}

func (uc *ListClientsUseCase) Execute(ctx context.Context) ([]response.ClientResponse, error) {
	clients, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(clients), nil
}
