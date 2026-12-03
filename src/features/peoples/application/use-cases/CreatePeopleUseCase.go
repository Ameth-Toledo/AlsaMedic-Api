package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/application/dtos/request"
	"AlsaMedic-Api/src/features/peoples/application/dtos/response"
	"AlsaMedic-Api/src/features/peoples/domain"
	"AlsaMedic-Api/src/features/peoples/domain/entities"
)

type CreatePeopleUseCase struct {
	repo domain.IPeoplesRepository
}

func NewCreatePeopleUseCase(repo domain.IPeoplesRepository) *CreatePeopleUseCase {
	return &CreatePeopleUseCase{repo: repo}
}

func (uc *CreatePeopleUseCase) Execute(ctx context.Context, req request.CreatePeopleRequest) (*response.PeopleResponse, error) {
	birthDate, err := parseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
	}

	people := &entities.People{
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		DocumentType:   req.DocumentType,
		DocumentNumber: req.DocumentNumber,
		BirthDate:      birthDate,
		Gender:         req.Gender,
		Phone:          req.Phone,
		Address:        req.Address,
	}

	if err := uc.repo.Save(ctx, people); err != nil {
		return nil, err
	}

	result := response.FromEntity(people)
	return &result, nil
}
