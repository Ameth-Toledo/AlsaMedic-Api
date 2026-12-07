package response

import "AlsaMedic-Api/src/features/suppliers/domain/entities"

func FromEntities(suppliers []entities.Supplier) []SupplierResponse {
	results := make([]SupplierResponse, 0, len(suppliers))
	for i := range suppliers {
		results = append(results, FromEntity(&suppliers[i]))
	}
	return results
}
