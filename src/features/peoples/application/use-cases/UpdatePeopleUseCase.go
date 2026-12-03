package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/application/dtos/request"
	"AlsaMedic-Api/src/features/peoples/application/dtos/response"
	"AlsaMedic-Api/src/features/peoples/domain"
	"AlsaMedic-Api/src/features/peoples/domain/entities"
)

type UpdatePeopleUseCase struct {
	repo domain.IPeoplesRepository
}

func NewUpdatePeopleUseCase(repo domain.IPeoplesRepository) *UpdatePeopleUseCase {
	return &UpdatePeopleUseCase{repo: repo}
}

func (uc *UpdatePeopleUseCase) Execute(ctx context.Context, id string, req request.UpdatePeopleRequest) (*response.PeopleResponse, error) {
	birthDate, err := parseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
	}

	people := &entities.People{
		ID:             id,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		DocumentType:   req.DocumentType,
		DocumentNumber: req.DocumentNumber,
		BirthDate:      birthDate,
		Gender:         req.Gender,
		Phone:          req.Phone,
		Address:        req.Address,
	}

	if err := uc.repo.Update(ctx, people); err != nil {
		return nil, err
	}

	result := response.FromEntity(people)
	return &result, nil
}
