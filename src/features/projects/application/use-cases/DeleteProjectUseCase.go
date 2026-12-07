package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/projects/domain"
)

type DeleteProjectUseCase struct {
	repo domain.IProjectsRepository
}

func NewDeleteProjectUseCase(repo domain.IProjectsRepository) *DeleteProjectUseCase {
	return &DeleteProjectUseCase{repo: repo}
}

func (uc *DeleteProjectUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
