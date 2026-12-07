package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/projects/application/dtos/request"
	"AlsaMedic-Api/src/features/projects/application/dtos/response"
	"AlsaMedic-Api/src/features/projects/domain"
)

type UpdateProjectUseCase struct {
	repo domain.IProjectsRepository
}

func NewUpdateProjectUseCase(repo domain.IProjectsRepository) *UpdateProjectUseCase {
	return &UpdateProjectUseCase{repo: repo}
}

func (uc *UpdateProjectUseCase) Execute(ctx context.Context, id string, req request.UpdateProjectRequest) (*response.ProjectResponse, error) {
	project, err := buildProject(projectFields(req))
	if err != nil {
		return nil, err
	}
	project.ID = id

	if err := uc.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	result := response.FromEntity(project)
	return &result, nil
}
