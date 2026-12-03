package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/domain"
)

type DeletePeopleUseCase struct {
	repo domain.IPeoplesRepository
}

func NewDeletePeopleUseCase(repo domain.IPeoplesRepository) *DeletePeopleUseCase {
	return &DeletePeopleUseCase{repo: repo}
}

func (uc *DeletePeopleUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
