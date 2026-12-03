package response

import "time"

type PeopleResponse struct {
	ID             string    `json:"id"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	DocumentType   *string   `json:"document_type,omitempty"`
	DocumentNumber *string   `json:"document_number,omitempty"`
	BirthDate      *string   `json:"birth_date,omitempty"`
	Gender         *string   `json:"gender,omitempty"`
	Phone          *string   `json:"phone,omitempty"`
	Address        *string   `json:"address,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
