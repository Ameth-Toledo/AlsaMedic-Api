package usecases

import (
	"context"
	"strings"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/dtos/response"
	"AlsaMedic-Api/src/features/auth/domain"
	"AlsaMedic-Api/src/features/auth/domain/entities"
)

type RegisterUseCase struct {
	repo domain.IUsersRepository
}

func NewRegisterUseCase(repo domain.IUsersRepository) *RegisterUseCase {
	return &RegisterUseCase{repo: repo}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, req request.RegisterRequest) (*response.UserResponse, error) {
	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &entities.User{
		PersonaID:    strings.TrimSpace(req.PersonaID),
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		PasswordHash: passwordHash,
	}

	if err := uc.repo.Save(ctx, user); err != nil {
		return nil, err
	}

	result := response.FromEntity(user)
	return &result, nil
}
