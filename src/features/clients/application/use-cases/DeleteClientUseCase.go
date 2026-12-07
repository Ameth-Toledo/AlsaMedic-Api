package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/clients/domain"
)

type DeleteClientUseCase struct {
	repo domain.IClientsRepository
}

func NewDeleteClientUseCase(repo domain.IClientsRepository) *DeleteClientUseCase {
	return &DeleteClientUseCase{repo: repo}
}

func (uc *DeleteClientUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
