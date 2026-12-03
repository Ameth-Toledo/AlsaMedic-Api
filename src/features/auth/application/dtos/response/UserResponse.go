package response

import "time"

type UserResponse struct {
	ID        string    `json:"id"`
	PersonaID string    `json:"persona_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
