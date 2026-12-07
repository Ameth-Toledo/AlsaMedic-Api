package entities

import (
	"math"
	"time"
)

type Calculation struct {
	Installment   float64
	TotalToPay    float64
	TotalInterest float64
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// CalculateCredit obtiene la cuota, el total a pagar y los intereses. Con tasa anual usa el
// sistema francés (cuota fija); con total pactado reparte ese total en partes iguales.
func CalculateCredit(amount float64, method string, annualRate float64, fixedTotal float64, termMonths int) Calculation {
	if !finite(amount) || amount <= 0 || termMonths <= 0 {
		return Calculation{}
	}

	months := float64(termMonths)

	if method == MethodFixed {
		total := 0.0
		if finite(fixedTotal) && fixedTotal > 0 {
			total = fixedTotal
		}

		return Calculation{
			Installment:   RoundMoney(total / months),
			TotalToPay:    RoundMoney(total),
			TotalInterest: RoundMoney(math.Max(0, total-amount)),
		}
	}

	rate := 0.0
	if finite(annualRate) && annualRate >= 0 {
		rate = annualRate
	}

	monthlyRate := rate / 100 / 12
	var installment float64
	if monthlyRate == 0 {
		installment = amount / months
	} else {
		installment = (amount * monthlyRate) / (1 - math.Pow(1+monthlyRate, -months))
	}

	totalToPay := RoundMoney(installment * months)

	return Calculation{
		Installment:   RoundMoney(installment),
		TotalToPay:    totalToPay,
		TotalInterest: RoundMoney(math.Max(0, totalToPay-amount)),
	}
}

// addMonths suma meses a la fecha; un día que no existe en el mes destino pasa al mes siguiente
// (31 de enero + 1 mes = 3 de marzo), igual que el frontend.
func addMonths(date time.Time, months int) time.Time {
	return time.Date(date.Year(), date.Month()+time.Month(months), date.Day(), 0, 0, 0, 0, time.UTC)
}

// BuildSchedule genera la tabla de amortización del crédito.
func BuildSchedule(credit *Credit) []Installment {
	if credit.TermMonths <= 0 || credit.Amount <= 0 {
		return nil
	}

	schedule := make([]Installment, 0, credit.TermMonths)
	totalInterest := math.Max(0, credit.TotalToPay-credit.Amount)
	balance := credit.Amount
	interestPaid := 0.0
	monthlyRate := credit.AnnualRate / 100 / 12

	for number := 1; number <= credit.TermMonths; number++ {
		isLast := number == credit.TermMonths
		var interest, principal float64

		if credit.Method == MethodFixed {
			if isLast {
				interest = RoundMoney(totalInterest - interestPaid)
				principal = balance
			} else {
				interest = RoundMoney(totalInterest / float64(credit.TermMonths))
				principal = math.Min(balance, RoundMoney(credit.Amount/float64(credit.TermMonths)))
			}
		} else {
			interest = RoundMoney(balance * monthlyRate)
			if isLast {
				principal = balance
			} else {
				principal = math.Min(balance, math.Max(0, RoundMoney(credit.Installment-interest)))
			}
		}

		interestPaid = RoundMoney(interestPaid + interest)
		balance = RoundMoney(math.Max(0, balance-principal))

		schedule = append(schedule, Installment{
			Number:    number,
			DueDate:   addMonths(credit.Date, number),
			Amount:    RoundMoney(principal + interest),
			Principal: RoundMoney(principal),
			Interest:  interest,
			Balance:   balance,
		})
	}

	return schedule
}

// startIndex es la primera cuota que lo pagado hasta ahora todavía no cubre completa.
func startIndex(schedule []Installment, paid float64) int {
	cumulative := 0.0

	for index, installment := range schedule {
		if RoundMoney(cumulative+installment.Amount) > paid+settledTolerance {
			return index
		}
		cumulative = RoundMoney(cumulative + installment.Amount)
	}

	return int(math.Max(0, float64(len(schedule)-1)))
}

type Split struct {
	Principal float64
	Interest  float64
}

// SplitPayment reparte un pago entre interés y capital siguiendo la tabla: cada cuota cubre
// primero su interés y luego su capital. El pago que liquida el saldo va completo a capital.
func SplitPayment(credit *Credit, amount float64) Split {
	figures := credit.Figures()
	applied := RoundMoney(math.Min(math.Max(0, amount), figures.Balance))

	if applied <= 0 {
		return Split{}
	}
	if figures.IsSettled || applied >= figures.Balance-settledTolerance {
		return Split{Principal: figures.Balance}
	}

	remaining := applied
	principal, interest := 0.0, 0.0

	for index := startIndex(credit.Schedule, figures.Paid); index < len(credit.Schedule) && remaining > 0; index++ {
		installment := credit.Schedule[index]

		interestPortion := math.Min(remaining, installment.Interest)
		interest = RoundMoney(interest + interestPortion)
		remaining = RoundMoney(remaining - interestPortion)

		principalPortion := math.Min(remaining, installment.Principal)
		principal = RoundMoney(principal + principalPortion)
		remaining = RoundMoney(remaining - principalPortion)
	}

	if remaining > 0 {
		principal = RoundMoney(principal + math.Min(remaining, RoundMoney(figures.Balance-principal)))
	}

	// Capital + interés deben sumar exactamente el pago; si el redondeo los desfasa, el capital absorbe la diferencia.
	if RoundMoney(principal+interest) != applied {
		principal = RoundMoney(applied - interest)
	}

	return Split{Principal: principal, Interest: interest}
}
