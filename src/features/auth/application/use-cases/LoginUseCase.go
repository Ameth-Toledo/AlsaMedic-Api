package usecases

import (
	"context"
	"errors"
	"strings"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/application/dtos/response"
	"AlsaMedic-Api/src/features/auth/domain"
)

type LoginUseCase struct {
	repo       domain.IUsersRepository
	jwtManager *security.JWTManager
}

func NewLoginUseCase(repo domain.IUsersRepository, jwtManager *security.JWTManager) *LoginUseCase {
	return &LoginUseCase{
		repo:       repo,
		jwtManager: jwtManager,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, req request.LoginRequest) (*response.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := uc.repo.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	valid, err := security.VerifyPassword(user.PasswordHash, req.Password)
	if err != nil || !valid {
		return nil, ErrInvalidCredentials
	}

	token, expiresAt, err := uc.jwtManager.Generate(user.ID, user.PersonaID, user.Email)
	if err != nil {
		return nil, err
	}

	return &response.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      response.FromEntity(user),
	}, nil
}
