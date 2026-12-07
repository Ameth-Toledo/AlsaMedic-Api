package entities

import (
	"math"
	"time"
)

const (
	MethodRate  = "rate"
	MethodFixed = "fixed"

	MethodTransfer = "Transferencia"
	MethodCash     = "Efectivo"
	MethodCard     = "Tarjeta"
	MethodCheck    = "Cheque"

	TypeIncome  = "Ingreso"
	TypeExpense = "Egreso"

	CategoryReceived = "Crédito recibido"
	CategoryPayment  = "Pago de crédito"

	// settledTolerance es lo que cuenta como saldo cero (menos de un centavo).
	settledTolerance = 0.004
)

func RoundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

type Installment struct {
	Number    int
	DueDate   time.Time
	Amount    float64
	Principal float64
	Interest  float64
	Balance   float64
}

type Payment struct {
	ID        string
	Date      time.Time
	Amount    float64
	Principal float64
	Interest  float64
	Method    string
	Note      *string
}

type Credit struct {
	ID          string
	Number      int
	Folio       string
	Creditor    string
	Method      string
	Amount      float64
	AnnualRate  float64
	TermMonths  int
	Installment float64
	TotalToPay  float64
	Interest    float64
	Date        time.Time
	Notes       *string
	Schedule    []Installment
	Payments    []Payment
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Movement es el asiento que el crédito genera en el libro de ingresos y egresos.
type Movement struct {
	ID       string
	Number   int
	Folio    string
	Type     string
	Category string
	Date     time.Time
	Amount   float64
	Concept  string
}

type Figures struct {
	Paid          float64
	PrincipalPaid float64
	InterestPaid  float64
	Balance       float64
	IsSettled     bool
}

// Figures calcula lo pagado y el saldo de capital: el saldo baja solo con el capital de cada pago.
func (c *Credit) Figures() Figures {
	paid, principal, interest := 0.0, 0.0, 0.0
	for _, payment := range c.Payments {
		paid += payment.Amount
		principal += payment.Principal
		interest += payment.Interest
	}

	balance := RoundMoney(math.Max(0, c.Amount-RoundMoney(principal)))

	return Figures{
		Paid:          RoundMoney(paid),
		PrincipalPaid: RoundMoney(principal),
		InterestPaid:  RoundMoney(interest),
		Balance:       balance,
		IsSettled:     balance <= settledTolerance,
	}
}

type Summary struct {
	Total        int
	Active       int
	Payable      float64
	InterestPaid float64
}

func Summarize(credits []Credit) Summary {
	summary := Summary{Total: len(credits)}
	payable, interest := 0.0, 0.0

	for i := range credits {
		figures := credits[i].Figures()
		if !figures.IsSettled {
			summary.Active++
		}
		payable += figures.Balance
		interest += figures.InterestPaid
	}

	summary.Payable = RoundMoney(payable)
	summary.InterestPaid = RoundMoney(interest)

	return summary
}
