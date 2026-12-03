package response

import (
	"AlsaMedic-Api/src/features/peoples/domain/entities"
)

func FromEntity(people *entities.People) PeopleResponse {
	result := PeopleResponse{
		ID:             people.ID,
		FirstName:      people.FirstName,
		LastName:       people.LastName,
		DocumentType:   people.DocumentType,
		DocumentNumber: people.DocumentNumber,
		Gender:         people.Gender,
		Phone:          people.Phone,
		Address:        people.Address,
		CreatedAt:      people.CreatedAt,
		UpdatedAt:      people.UpdatedAt,
	}

	if people.BirthDate != nil {
		birthDate := people.BirthDate.Format("2006-01-02")
		result.BirthDate = &birthDate
	}

	return result
}
