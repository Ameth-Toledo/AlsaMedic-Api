package response

type TotalsResponse struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Balance float64 `json:"balance"`
}

type MonthResponse struct {
	Key     string  `json:"key"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type TrendResponse struct {
	Income    float64   `json:"income"`
	Expense   float64   `json:"expense"`
	Net       float64   `json:"net"`
	NetChange *float64  `json:"net_change"`
	Series    []float64 `json:"series"`
}

type MovementResponse struct {
	ID       string  `json:"id"`
	Number   int     `json:"number"`
	Folio    string  `json:"folio"`
	Date     string  `json:"date"`
	Type     string  `json:"type"`
	Amount   float64 `json:"amount"`
	Category string  `json:"category"`
	Concept  string  `json:"concept"`
}

type BankResponse struct {
	Totals         TotalsResponse     `json:"totals"`
	CreditIncome   float64            `json:"credit_income"`
	CreditPayments float64            `json:"credit_payments"`
	InventoryCost  float64            `json:"inventory_cost"`
	CashFlow       []MonthResponse    `json:"cash_flow"`
	Trend          TrendResponse      `json:"trend"`
	Recent         []MovementResponse `json:"recent"`
}
