package response

import "time"

type InstallmentResponse struct {
	Number    int     `json:"number"`
	DueDate   string  `json:"due_date"`
	Amount    float64 `json:"amount"`
	Principal float64 `json:"principal"`
	Interest  float64 `json:"interest"`
	Balance   float64 `json:"balance"`
}

type PaymentResponse struct {
	ID        string  `json:"id"`
	Date      string  `json:"date"`
	Amount    float64 `json:"amount"`
	Principal float64 `json:"principal"`
	Interest  float64 `json:"interest"`
	Method    string  `json:"method"`
	Note      *string `json:"note,omitempty"`
}

type FiguresResponse struct {
	Paid          float64 `json:"paid"`
	PrincipalPaid float64 `json:"principal_paid"`
	InterestPaid  float64 `json:"interest_paid"`
	Balance       float64 `json:"balance"`
	Settled       bool    `json:"settled"`
}

type CreditResponse struct {
	ID                string                `json:"id"`
	Number            int                   `json:"number"`
	Folio             string                `json:"folio"`
	Creditor          string                `json:"creditor"`
	CalculationMethod string                `json:"calculation_method"`
	Amount            float64               `json:"amount"`
	AnnualRate        float64               `json:"annual_rate"`
	TermMonths        int                   `json:"term_months"`
	Installment       float64               `json:"installment"`
	TotalToPay        float64               `json:"total_to_pay"`
	TotalInterest     float64               `json:"total_interest"`
	Date              string                `json:"date"`
	Notes             *string               `json:"notes,omitempty"`
	Schedule          []InstallmentResponse `json:"schedule"`
	Payments          []PaymentResponse     `json:"payments"`
	Figures           FiguresResponse       `json:"figures"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

type MovementResponse struct {
	ID       string  `json:"id"`
	Number   int     `json:"number"`
	Folio    string  `json:"folio"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Date     string  `json:"date"`
	Amount   float64 `json:"amount"`
	Concept  string  `json:"concept"`
}

// CreditWithMovementResponse acompaña al crédito con el asiento que generó en el libro.
type CreditWithMovementResponse struct {
	Credit   CreditResponse   `json:"credit"`
	Movement MovementResponse `json:"movement"`
}

type SummaryResponse struct {
	Total        int     `json:"total"`
	Active       int     `json:"active"`
	Payable      float64 `json:"payable"`
	InterestPaid float64 `json:"interest_paid"`
}

type OverviewResponse struct {
	Summary SummaryResponse  `json:"summary"`
	Credits []CreditResponse `json:"credits"`
}
