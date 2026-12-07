package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/projects/application/dtos/response"
	"AlsaMedic-Api/src/features/projects/domain"
)

type GetProjectByIDUseCase struct {
	repo domain.IProjectsRepository
}

func NewGetProjectByIDUseCase(repo domain.IProjectsRepository) *GetProjectByIDUseCase {
	return &GetProjectByIDUseCase{repo: repo}
}

func (uc *GetProjectByIDUseCase) Execute(ctx context.Context, id string) (*response.ProjectResponse, error) {
	project, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(project)
	return &result, nil
}
