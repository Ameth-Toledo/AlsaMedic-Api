package request

type CreateCreditRequest struct {
	Creditor          string   `json:"creditor"`
	CalculationMethod string   `json:"calculation_method"` // "rate" (tasa anual) o "fixed" (total pactado)
	Amount            float64  `json:"amount"`
	AnnualRate        *float64 `json:"annual_rate"`
	FixedTotal        *float64 `json:"fixed_total"`
	TermMonths        int      `json:"term_months"`
	Date              string   `json:"date"`
	Notes             *string  `json:"notes"`
}
