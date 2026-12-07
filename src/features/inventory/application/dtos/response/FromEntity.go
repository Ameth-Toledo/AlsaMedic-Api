package response

import "AlsaMedic-Api/src/features/inventory/domain/entities"

const dateLayout = "2006-01-02"

func ProductFromEntity(product *entities.Product) ProductResponse {
	return ProductResponse{
		ID:           product.ID,
		Number:       product.Number,
		Name:         product.Name,
		SKU:          product.SKU,
		Unit:         product.Unit,
		Stock:        product.Stock,
		MinimumStock: product.MinimumStock,
		Cost:         product.Cost,
		Price:        product.Price,
		ProjectID:    product.ProjectID,
		CreatedAt:    product.CreatedAt,
		UpdatedAt:    product.UpdatedAt,
	}
}

func ProductsFromEntities(products []entities.Product) []ProductResponse {
	results := make([]ProductResponse, 0, len(products))
	for i := range products {
		results = append(results, ProductFromEntity(&products[i]))
	}
	return results
}

func MovementFromEntity(movement *entities.Movement) MovementResponse {
	return MovementResponse{
		ID:        movement.ID,
		Number:    movement.Number,
		ProductID: movement.ProductID,
		Date:      movement.Date.Format(dateLayout),
		Type:      movement.Type,
		Quantity:  movement.Quantity,
		Note:      movement.Note,
		SaleFolio: movement.SaleFolio,
		CreatedAt: movement.CreatedAt,
	}
}

func MovementsFromEntities(movements []entities.Movement) []MovementResponse {
	results := make([]MovementResponse, 0, len(movements))
	for i := range movements {
		results = append(results, MovementFromEntity(&movements[i]))
	}
	return results
}
