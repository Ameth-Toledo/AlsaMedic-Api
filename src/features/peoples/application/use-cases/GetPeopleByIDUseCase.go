package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/application/dtos/response"
	"AlsaMedic-Api/src/features/peoples/domain"
)

type GetPeopleByIDUseCase struct {
	repo domain.IPeoplesRepository
}

func NewGetPeopleByIDUseCase(repo domain.IPeoplesRepository) *GetPeopleByIDUseCase {
	return &GetPeopleByIDUseCase{repo: repo}
}

func (uc *GetPeopleByIDUseCase) Execute(ctx context.Context, id string) (*response.PeopleResponse, error) {
	people, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(people)
	return &result, nil
}
