package request

type CreateSupplierRequest struct {
	Name    string  `json:"name"`
	Contact *string `json:"contact"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	RFC     *string `json:"rfc"`
	Address *string `json:"address"`
	Notes   *string `json:"notes"`
}
