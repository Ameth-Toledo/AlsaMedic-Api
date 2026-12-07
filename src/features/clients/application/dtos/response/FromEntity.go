package response

import "AlsaMedic-Api/src/features/clients/domain/entities"

func FromEntity(client *entities.Client) ClientResponse {
	return ClientResponse{
		ID:        client.ID,
		Number:    client.Number,
		Name:      client.Name,
		Contact:   client.Contact,
		Phone:     client.Phone,
		Email:     client.Email,
		RFC:       client.RFC,
		Address:   client.Address,
		Notes:     client.Notes,
		CreatedAt: client.CreatedAt,
		UpdatedAt: client.UpdatedAt,
	}
}
