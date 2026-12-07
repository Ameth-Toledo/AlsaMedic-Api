package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/projects/application/dtos/response"
	"AlsaMedic-Api/src/features/projects/domain"
)

type ListProjectsUseCase struct {
	repo domain.IProjectsRepository
}

func NewListProjectsUseCase(repo domain.IProjectsRepository) *ListProjectsUseCase {
	return &ListProjectsUseCase{repo: repo}
}

func (uc *ListProjectsUseCase) Execute(ctx context.Context) ([]response.ProjectResponse, error) {
	projects, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(projects), nil
}
