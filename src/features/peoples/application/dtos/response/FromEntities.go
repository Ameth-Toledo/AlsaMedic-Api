package response

import (
	"AlsaMedic-Api/src/features/peoples/domain/entities"
)

func FromEntities(peoples []entities.People) []PeopleResponse {
	results := make([]PeopleResponse, 0, len(peoples))
	for i := range peoples {
		results = append(results, FromEntity(&peoples[i]))
	}
	return results
}
