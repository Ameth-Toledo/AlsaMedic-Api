package response

import (
	"AlsaMedic-Api/src/features/auth/domain/entities"
)

func FromEntity(user *entities.User) UserResponse {
	name := user.Name
	if name == "" {
		name = user.Email
	}

	return UserResponse{
		ID:        user.ID,
		PersonaID: user.PersonaID,
		Name:      name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
