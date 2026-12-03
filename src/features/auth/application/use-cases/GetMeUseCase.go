package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/auth/application/dtos/response"
	"AlsaMedic-Api/src/features/auth/domain"
)

type GetMeUseCase struct {
	repo domain.IUsersRepository
}

func NewGetMeUseCase(repo domain.IUsersRepository) *GetMeUseCase {
	return &GetMeUseCase{repo: repo}
}

func (uc *GetMeUseCase) Execute(ctx context.Context, userID string) (*response.UserResponse, error) {
	user, err := uc.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(user)
	return &result, nil
}
