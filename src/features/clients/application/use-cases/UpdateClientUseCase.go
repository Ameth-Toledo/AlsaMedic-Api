package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/clients/application/dtos/request"
	"AlsaMedic-Api/src/features/clients/application/dtos/response"
	"AlsaMedic-Api/src/features/clients/domain"
)

type UpdateClientUseCase struct {
	repo domain.IClientsRepository
}

func NewUpdateClientUseCase(repo domain.IClientsRepository) *UpdateClientUseCase {
	return &UpdateClientUseCase{repo: repo}
}

func (uc *UpdateClientUseCase) Execute(ctx context.Context, id string, req request.UpdateClientRequest) (*response.ClientResponse, error) {
	client, err := buildClient(req.Name, req.Contact, req.Phone, req.Email, req.RFC, req.Address, req.Notes)
	if err != nil {
		return nil, err
	}
	client.ID = id

	if err := uc.repo.Update(ctx, client); err != nil {
		return nil, err
	}

	result := response.FromEntity(client)
	return &result, nil
}
