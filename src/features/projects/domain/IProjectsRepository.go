package domain

import (
	"context"

	"AlsaMedic-Api/src/features/projects/domain/entities"
)

type IProjectsRepository interface {
	Save(ctx context.Context, project *entities.Project) error
	Update(ctx context.Context, project *entities.Project) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.Project, error)
	FindAll(ctx context.Context) ([]entities.Project, error)
}
