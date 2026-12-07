package response

import "AlsaMedic-Api/src/features/clients/domain/entities"

func FromEntities(clients []entities.Client) []ClientResponse {
	results := make([]ClientResponse, 0, len(clients))
	for i := range clients {
		results = append(results, FromEntity(&clients[i]))
	}
	return results
}
