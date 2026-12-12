package entities

import "time"

// Plan son las filas que se guardan en la base, ya traducidas, con sus UUID y folios.
// Los importes van a 2 decimales y las cantidades a 3, como las columnas de la base.
type Plan struct {
	Settings           *SettingsRow
	Categories         []CategoryRow
	Clients            []ClientRow
	Suppliers          []SupplierRow
	Projects           []ProjectRow
	Products           []ProductRow
	Quotations         []QuotationRow
	Sales              []SaleRow
	Purchases          []PurchaseRow
	SupplierPayments   []SupplierPaymentRow
	Credits            []CreditRow
	InventoryMovements []InventoryMovementRow
	Transactions       []TransactionRow
}

type SettingsRow struct {
	BusinessName string
	Slogan       string
	Currency     string
	Theme        string
}

type CategoryRow struct {
	Type string
	Name string
}

type ClientRow struct {
	ID        string
	Number    int
	Name      string
	Contact   *string
	Phone     *string
	Email     *string
	RFC       *string
	Address   *string
	Notes     *string
	CreatedAt *time.Time
}

type SupplierRow struct {
	ID        string
	Number    int
	Name      string
	Contact   *string
	Phone     *string
	Email     *string
	RFC       *string
	Notes     *string
	CreatedAt *time.Time
}

type ProjectRow struct {
	ID         string
	Number     int
	Name       string
	Kind       string
	Status     string
	ClientID   *string
	IncomeGoal float64
	StartDate  *time.Time
	TargetDate *time.Time
	Notes      *string
	CreatedAt  *time.Time
}

type ProductRow struct {
	ID           string
	Number       int
	Name         string
	SKU          *string
	Unit         string
	Stock        float64
	MinimumStock float64
	Cost         float64
	Price        float64
	ProjectID    *string
	CreatedAt    *time.Time
}

type QuotationLineRow struct {
	Description string
	Quantity    float64
	UnitPrice   float64
	ProductID   *string
}

type QuotationRow struct {
	ID           string
	Folio        string
	Date         time.Time
	ClientID     *string
	ClientName   string
	ValidityDays int
	IVARate      float64
	Status       string
	Notes        *string
	// SaleID se enlaza después de crear la venta.
	SaleID    *string
	Lines     []QuotationLineRow
	CreatedAt *time.Time
}

type SaleConceptRow struct {
	Description string
	Type        string
	Quantity    float64
	UnitPrice   float64
	ProductID   *string
}

type SalePaymentRow struct {
	ID        string
	Date      time.Time
	Amount    float64
	Method    string
	Reference *string
	Note      *string
}

type SaleRow struct {
	ID          string
	Folio       string
	Date        time.Time
	ClientID    string
	ProjectID   *string
	QuotationID *string
	Notes       *string
	Concepts    []SaleConceptRow
	Payments    []SalePaymentRow
}

type PurchaseItemRow struct {
	ProductID string
	Quantity  float64
	Detail    *string
}

type PurchaseRow struct {
	ID          string
	SupplierID  string
	Date        time.Time
	Concept     string
	Subtotal    float64
	Shipping    float64
	Tax         float64
	IVAWithheld float64
	ISRWithheld float64
	Items       []PurchaseItemRow
}

type SupplierPaymentRow struct {
	ID         string
	SupplierID string
	Date       time.Time
	Amount     float64
	Method     string
}

type CreditInstallmentRow struct {
	Number    int
	DueDate   time.Time
	Amount    float64
	Principal float64
	Interest  float64
	Balance   float64
}

type CreditPaymentRow struct {
	ID        string
	Date      time.Time
	Amount    float64
	Principal float64
	Interest  float64
	Method    string
	Note      *string
}

type CreditRow struct {
	ID            string
	Number        int
	Creditor      string
	Method        string
	Amount        float64
	AnnualRate    float64
	TermMonths    int
	Installment   float64
	TotalToPay    float64
	TotalInterest float64
	Date          time.Time
	Notes         *string
	Installments  []CreditInstallmentRow
	Payments      []CreditPaymentRow
	CreatedAt     *time.Time
}

type InventoryMovementRow struct {
	Number     int
	ProductID  string
	Date       time.Time
	Type       string
	Quantity   float64
	Note       *string
	SaleID     *string
	PurchaseID *string
}

// TransactionRow es un movimiento del libro. Como máximo uno de los cuatro enlaces tiene valor.
type TransactionRow struct {
	Number            int
	Date              time.Time
	Type              string
	Amount            float64
	Category          string
	Concept           string
	Automatic         bool
	ProjectID         *string
	SalePaymentID     *string
	SupplierPaymentID *string
	CreditID          *string
	CreditPaymentID   *string
}
