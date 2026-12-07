package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/projects/application/dtos/request"
	"AlsaMedic-Api/src/features/projects/application/dtos/response"
	"AlsaMedic-Api/src/features/projects/domain"
)

type CreateProjectUseCase struct {
	repo domain.IProjectsRepository
}

func NewCreateProjectUseCase(repo domain.IProjectsRepository) *CreateProjectUseCase {
	return &CreateProjectUseCase{repo: repo}
}

func (uc *CreateProjectUseCase) Execute(ctx context.Context, req request.CreateProjectRequest) (*response.ProjectResponse, error) {
	project, err := buildProject(projectFields(req))
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, project); err != nil {
		return nil, err
	}

	result := response.FromEntity(project)
	return &result, nil
}
