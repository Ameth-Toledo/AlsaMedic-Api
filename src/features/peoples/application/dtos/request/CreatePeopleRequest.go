package request

type CreatePeopleRequest struct {
	FirstName      string  `json:"first_name" binding:"required"`
	LastName       string  `json:"last_name" binding:"required"`
	DocumentType   *string `json:"document_type"`
	DocumentNumber *string `json:"document_number"`
	BirthDate      *string `json:"birth_date"`
	Gender         *string `json:"gender"`
	Phone          *string `json:"phone"`
	Address        *string `json:"address"`
}
