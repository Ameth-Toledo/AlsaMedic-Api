package request

type ListPurchasesQuery struct {
	SupplierID string `form:"supplier_id" binding:"omitempty,uuid"`
}
