package response

import "AlsaMedic-Api/src/features/suppliers/domain/entities"

func FromEntity(supplier *entities.Supplier) SupplierResponse {
	return SupplierResponse{
		ID:        supplier.ID,
		Number:    supplier.Number,
		Code:      supplier.Code,
		Name:      supplier.Name,
		Contact:   supplier.Contact,
		Phone:     supplier.Phone,
		Email:     supplier.Email,
		RFC:       supplier.RFC,
		Address:   supplier.Address,
		Notes:     supplier.Notes,
		CreatedAt: supplier.CreatedAt,
		UpdatedAt: supplier.UpdatedAt,
	}
}
