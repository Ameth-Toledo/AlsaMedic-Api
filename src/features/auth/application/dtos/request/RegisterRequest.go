package request

type RegisterRequest struct {
	PersonaID string `json:"persona_id" binding:"required,uuid"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8"`
}
