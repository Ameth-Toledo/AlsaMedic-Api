package usecases

import (
	"context"
	"errors"
	"testing"

	"AlsaMedic-Api/src/core/security"
	"AlsaMedic-Api/src/features/auth/application/dtos/request"
	"AlsaMedic-Api/src/features/auth/domain"
	"AlsaMedic-Api/src/features/auth/domain/entities"
)

type fakeUsers struct {
	user    *entities.User
	updated string
}

func (f *fakeUsers) Save(context.Context, *entities.User) error { return nil }
func (f *fakeUsers) FindByEmail(context.Context, string) (*entities.User, error) {
	return f.user, nil
}
func (f *fakeUsers) FindByID(_ context.Context, id string) (*entities.User, error) {
	if f.user == nil || f.user.ID != id {
		return nil, domain.ErrUserNotFound
	}
	return f.user, nil
}
func (f *fakeUsers) UpdatePassword(_ context.Context, _ string, hash string) error {
	f.updated = hash
	return nil
}

func newFake(t *testing.T, password string) *fakeUsers {
	t.Helper()
	hash, err := security.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeUsers{user: &entities.User{ID: "u1", PasswordHash: hash}}
}

func TestChangePassword(t *testing.T) {
	ctx := context.Background()

	t.Run("guarda la nueva contraseña cifrada y la anterior deja de servir", func(t *testing.T) {
		repo := newFake(t, "Actual123")
		err := NewChangePasswordUseCase(repo).Execute(ctx, "u1", request.ChangePasswordRequest{CurrentPassword: "Actual123", NewPassword: "v8aiP2ReM1!!"})
		if err != nil {
			t.Fatal(err)
		}
		if ok, _ := security.VerifyPassword(repo.updated, "v8aiP2ReM1!!"); !ok {
			t.Error("la contraseña nueva debe verificarse con lo guardado")
		}
		if ok, _ := security.VerifyPassword(repo.updated, "Actual123"); ok {
			t.Error("la contraseña anterior no debe servir")
		}
		if repo.updated == "v8aiP2ReM1!!" {
			t.Error("la contraseña no debe guardarse en claro")
		}
	})

	t.Run("rechaza una contraseña actual incorrecta sin cambiar nada", func(t *testing.T) {
		repo := newFake(t, "Actual123")
		err := NewChangePasswordUseCase(repo).Execute(ctx, "u1", request.ChangePasswordRequest{CurrentPassword: "otra", NewPassword: "Nueva12345"})
		if !errors.Is(err, ErrWrongCurrentPassword) || repo.updated != "" {
			t.Errorf("err = %v, guardó = %q", err, repo.updated)
		}
	})

	t.Run("rechaza repetir la misma contraseña", func(t *testing.T) {
		repo := newFake(t, "Actual123")
		err := NewChangePasswordUseCase(repo).Execute(ctx, "u1", request.ChangePasswordRequest{CurrentPassword: "Actual123", NewPassword: "Actual123"})
		if !errors.Is(err, ErrSamePassword) || repo.updated != "" {
			t.Errorf("err = %v, guardó = %q", err, repo.updated)
		}
	})

	t.Run("usuario inexistente", func(t *testing.T) {
		repo := newFake(t, "Actual123")
		err := NewChangePasswordUseCase(repo).Execute(ctx, "otro", request.ChangePasswordRequest{CurrentPassword: "Actual123", NewPassword: "Nueva12345"})
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("err = %v", err)
		}
	})
}
