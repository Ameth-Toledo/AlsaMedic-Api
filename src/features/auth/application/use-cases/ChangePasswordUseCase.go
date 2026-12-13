package usecases

import (
	"context"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/domain"
)

type ChangePasswordUseCase struct {
	repo domain.IUsersRepository
}

func NewChangePasswordUseCase(repo domain.IUsersRepository) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{repo: repo}
}

// Execute cambia la contraseña del usuario de la sesión, tras comprobar la actual.
func (uc *ChangePasswordUseCase) Execute(ctx context.Context, userID string, req request.ChangePasswordRequest) error {
	user, err := uc.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	valid, err := security.VerifyPassword(user.PasswordHash, req.CurrentPassword)
	if err != nil || !valid {
		return ErrWrongCurrentPassword
	}
	if req.CurrentPassword == req.NewPassword {
		return ErrSamePassword
	}

	hash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	return uc.repo.UpdatePassword(ctx, userID, hash)
}
