package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/clients/application/dtos/request"
	"AlsaMedic-Api/src/features/clients/application/dtos/response"
	"AlsaMedic-Api/src/features/clients/domain"
)

type CreateClientUseCase struct {
	repo domain.IClientsRepository
}

func NewCreateClientUseCase(repo domain.IClientsRepository) *CreateClientUseCase {
	return &CreateClientUseCase{repo: repo}
}

func (uc *CreateClientUseCase) Execute(ctx context.Context, req request.CreateClientRequest) (*response.ClientResponse, error) {
	client, err := buildClient(req.Name, req.Contact, req.Phone, req.Email, req.RFC, req.Address, req.Notes)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, client); err != nil {
		return nil, err
	}

	result := response.FromEntity(client)
	return &result, nil
}
