package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/application/dtos/response"
	"AlsaMedic-Api/src/features/peoples/domain"
)

type ListPeopleUseCase struct {
	repo domain.IPeoplesRepository
}

func NewListPeopleUseCase(repo domain.IPeoplesRepository) *ListPeopleUseCase {
	return &ListPeopleUseCase{repo: repo}
}

func (uc *ListPeopleUseCase) Execute(ctx context.Context) ([]response.PeopleResponse, error) {
	peoples, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(peoples), nil
}
