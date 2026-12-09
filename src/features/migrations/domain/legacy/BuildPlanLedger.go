package legacy

import (
	"fmt"

	"AlsaMedic-Api/src/features/credits/domain/entities"
	migration "AlsaMedic-Api/src/features/migrations/domain/entities"
)

var (
	salePaymentMethods   = []string{"Efectivo", "Transferencia", "Tarjeta", "Depósito", "Cheque", "Otro"}
	creditPaymentMethods = []string{"Transferencia", "Efectivo", "Tarjeta", "Cheque"}
)

// method busca el método entre los que acepta la base; si no existe usa `fallback` y lo avisa una vez.
func method(raw string, options []string, fallback, context string, log *Log) string {
	for _, option := range options {
		if Fold(option) == Fold(raw) {
			return option
		}
	}
	if raw == "" {
		log.Warn(context + ": el sistema anterior no guardó el método de pago, se usó " + fallback + ".")
	} else {
		log.Warn(fmt.Sprintf("%s: el método «%s» no existe en el sistema nuevo, se usó %s.", context, raw, fallback))
	}

	return fallback
}

// ledger arma los movimientos del libro conservando el número MOV- que cada uno tenía.
type ledger struct {
	log      *Log
	byRef    map[string]migration.LegacyTransaction
	consumed map[string]bool
	numbers  *numbers
	txns     []migration.LegacyTransaction
}

func newLedger(backup *migration.LegacyBackup, log *Log) *ledger {
	l := &ledger{log: log, byRef: map[string]migration.LegacyTransaction{}, consumed: map[string]bool{}, numbers: newNumbers(), txns: backup.Txns}
	for _, txn := range backup.Txns {
		l.numbers.reserve(txn.Folio)
		if txn.Ref != "" {
			l.byRef[txn.Ref] = txn
		}
	}

	return l
}

// numberFor devuelve el número del movimiento legado o uno nuevo si no existía.
func (l *ledger) numberFor(txn migration.LegacyTransaction, found bool, owner string) int {
	if found {
		return l.numbers.forFolio(txn.Folio, owner, l.log)
	}

	return l.numbers.next()
}

func (l *ledger) sale(sale migration.LegacySale, quotationID *string, plan *migration.Plan) migration.SaleRow {
	date, _ := ParseDate(sale.Date)
	row := migration.SaleRow{
		ID: NewID("sale", sale.ID), Folio: sale.Folio, Date: date, ClientID: NewID("client", sale.ClientID),
		ProjectID: idPtr("project", sale.ProjectID), QuotationID: quotationID, Notes: ptr(sale.Notes),
	}
	for _, item := range sale.Items {
		kind := "Producto"
		if item.Kind == "servicio" {
			kind = "Servicio"
		}
		row.Concepts = append(row.Concepts, migration.SaleConceptRow{
			Description: item.Desc, Type: kind, Quantity: Round3(item.Qty), UnitPrice: Round2(item.Price), ProductID: idPtr("product", item.ProductID),
		})
	}

	for _, mov := range sale.Movs {
		movDate, _ := ParseDate(mov.Date)
		payment := migration.SalePaymentRow{
			ID: NewID("payment", mov.ID), Date: movDate, Amount: Round2(mov.Amount),
			Method:    method(mov.Method, salePaymentMethods, "Otro", "Abono de "+sale.Folio, l.log),
			Reference: ptr(mov.Ref), Note: ptr(mov.Note),
		}
		row.Payments = append(row.Payments, payment)

		txn, found := l.byRef[sale.ID+"|"+mov.ID]
		if found {
			l.consumed[txn.ID] = true
		}
		category := "Cobro de venta"
		if found && txn.Category != "" {
			category = txn.Category
		}
		paymentID := payment.ID
		plan.Transactions = append(plan.Transactions, migration.TransactionRow{
			Number: l.numberFor(txn, found, "Abono de "+sale.Folio), Date: movDate, Type: "Ingreso", Amount: payment.Amount,
			Category: category, Concept: "Abono " + sale.Folio, Automatic: true, ProjectID: row.ProjectID, SalePaymentID: &paymentID,
		})
	}

	return row
}

func (l *ledger) purchases(backup *migration.LegacyBackup, plan *migration.Plan) {
	suppliers := map[string]string{}
	for _, supplier := range backup.Suppliers {
		suppliers[supplier.ID] = supplier.Name
	}

	for _, move := range backup.SupMoves {
		date, _ := ParseDate(move.Date)
		purchase := migration.PurchaseRow{
			ID: NewID("purchase", move.ID), SupplierID: NewID("supplier", move.SupplierID), Date: date, Concept: move.Concept,
			Subtotal: Round2(move.Subtotal), Shipping: Round2(move.Shipping), Tax: Round2(move.IVA),
			IVAWithheld: Round2(move.RetIVA), ISRWithheld: Round2(move.RetISR),
		}
		total := Round2(purchase.Subtotal + purchase.Shipping + purchase.Tax - purchase.IVAWithheld - purchase.ISRWithheld)
		if move.Amount != 0 && abs(Round2(move.Amount)-total) > 0.01 {
			l.log.Warn(fmt.Sprintf("Compra a %s (%s): el total anterior (%.2f) no coincide con el calculado (%.2f).", suppliers[move.SupplierID], move.Date, move.Amount, total))
		}
		for _, item := range move.Items {
			purchase.Items = append(purchase.Items, migration.PurchaseItemRow{ProductID: NewID("product", item.ProductID), Quantity: Round3(item.Qty), Detail: ptr(item.Desc)})
		}
		plan.Purchases = append(plan.Purchases, purchase)

		// Una compra pagada genera su pago y su egreso, como en el sistema nuevo; a crédito queda por pagar.
		if move.Credit || total <= 0 {
			continue
		}
		txn, found := l.byRef["sup:"+move.ID]
		if found {
			l.consumed[txn.ID] = true
		}
		paidOn := date
		if found {
			if parsed, ok := ParseDate(txn.Date); ok {
				paidOn = parsed
			}
		}
		paymentID := NewID("supplierpay", move.ID)
		plan.SupplierPayments = append(plan.SupplierPayments, migration.SupplierPaymentRow{
			ID: paymentID, SupplierID: purchase.SupplierID, Date: paidOn, Amount: total,
			Method: method("", creditPaymentMethods, "Transferencia", "Pagos a proveedores", l.log),
		})
		category, concept, project := "Compra de inventario", "Pago a "+suppliers[move.SupplierID], move.ProjectID
		if found {
			category = firstNonEmpty(txn.Category, category)
			concept = firstNonEmpty(txn.Desc, concept)
			project = firstNonEmpty(txn.ProjectID, project)
		}
		plan.Transactions = append(plan.Transactions, migration.TransactionRow{
			Number: l.numberFor(txn, found, "Compra a "+suppliers[move.SupplierID]), Date: paidOn, Type: "Egreso", Amount: total,
			Category: category, Concept: concept, Automatic: true, ProjectID: idPtr("project", project), SupplierPaymentID: &paymentID,
		})
	}
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}

	return value
}

func (l *ledger) credits(backup *migration.LegacyBackup, plan *migration.Plan) {
	numbers := newNumbers()
	for _, credit := range backup.Credits {
		numbers.reserve(credit.Folio)
	}

	for _, legacy := range backup.Credits {
		date, _ := ParseDate(legacy.StartDate)
		method := entities.MethodFixed
		switch {
		case legacy.Mode == "tasa":
			method = entities.MethodRate
		case legacy.Mode == "" && legacy.Rate > 0:
			method = entities.MethodRate
		}
		annualRate := 0.0
		fixedTotal := 0.0
		if method == entities.MethodRate {
			annualRate = legacy.Rate
		} else {
			fixedTotal = legacy.TotalToPay
		}
		calculation := entities.CalculateCredit(Round2(legacy.Amount), method, annualRate, fixedTotal, legacy.Term)
		creditID := NewID("credit", legacy.ID)
		row := migration.CreditRow{
			ID: creditID, Number: numbers.forFolio(legacy.Folio, "Crédito "+legacy.Creditor, l.log), Creditor: legacy.Creditor, Method: method,
			Amount: Round2(legacy.Amount), AnnualRate: annualRate, TermMonths: legacy.Term, Installment: calculation.Installment,
			TotalToPay: calculation.TotalToPay, TotalInterest: calculation.TotalInterest, Date: date, Notes: ptr(legacy.Note),
			CreatedAt: ParseTimestamp(legacy.CreatedAt),
		}
		schedule := entities.BuildSchedule(&entities.Credit{
			Method: method, Amount: row.Amount, AnnualRate: annualRate, TermMonths: legacy.Term,
			Installment: row.Installment, TotalToPay: row.TotalToPay, Date: date,
		})
		for _, installment := range schedule {
			row.Installments = append(row.Installments, migration.CreditInstallmentRow{
				Number: installment.Number, DueDate: installment.DueDate, Amount: installment.Amount,
				Principal: installment.Principal, Interest: installment.Interest, Balance: installment.Balance,
			})
		}

		if txn, found := l.byRef["cred:"+legacy.ID]; found {
			l.consumed[txn.ID] = true
			txnDate, _ := ParseDate(txn.Date)
			plan.Transactions = append(plan.Transactions, migration.TransactionRow{
				Number: l.numberFor(txn, true, "Crédito "+legacy.Folio), Date: txnDate, Type: "Ingreso", Amount: Round2(txn.Amount),
				Category: entities.CategoryReceived, Concept: firstNonEmpty(txn.Desc, "Crédito de "+legacy.Creditor), Automatic: true, CreditID: &creditID,
			})
		}

		for _, legacyPayment := range legacy.Payments {
			paymentDate, _ := ParseDate(legacyPayment.Date)
			amount := Round2(legacyPayment.Amount)
			interest := Round2(legacyPayment.Interes)
			if interest > amount || interest < 0 {
				interest = 0
			}
			// Capital + interés debe sumar el monto (restricción de la base).
			payment := migration.CreditPaymentRow{
				ID: NewID("creditpay", legacyPayment.ID), Date: paymentDate, Amount: amount, Principal: Round2(amount - interest),
				Interest: interest, Method: method0(l.log), Note: ptr(legacyPayment.Note),
			}
			row.Payments = append(row.Payments, payment)

			if txn, found := l.byRef["credpay:"+legacyPayment.ID]; found {
				l.consumed[txn.ID] = true
				txnDate, _ := ParseDate(txn.Date)
				paymentID := payment.ID
				plan.Transactions = append(plan.Transactions, migration.TransactionRow{
					Number: l.numberFor(txn, true, "Pago del crédito "+legacy.Folio), Date: txnDate, Type: "Egreso", Amount: Round2(txn.Amount),
					Category: entities.CategoryPayment, Concept: firstNonEmpty(txn.Desc, "Pago crédito "+legacy.Folio), Automatic: true, CreditPaymentID: &paymentID,
				})
			}
		}
		plan.Credits = append(plan.Credits, row)
	}
}

func method0(log *Log) string {
	return method("", creditPaymentMethods, "Transferencia", "Pagos de créditos", log)
}

// manual agrega lo que quedó del libro: lo que la persona capturó a mano. Un automático que no se
// pudo enlazar se conserva como manual para no perder dinero.
func (l *ledger) manual(plan *migration.Plan) {
	for _, txn := range l.txns {
		if l.consumed[txn.ID] {
			continue
		}
		if txn.Auto {
			l.log.Warn(fmt.Sprintf("Movimiento %s (%s): era automático y no se pudo enlazar; se importó como manual.", txn.Folio, firstNonEmpty(txn.Desc, txn.Category)))
		}
		date, _ := ParseDate(txn.Date)
		kind := "Egreso"
		if txn.Type == "ingreso" {
			kind = "Ingreso"
		}
		plan.Transactions = append(plan.Transactions, migration.TransactionRow{
			Number: l.numberFor(txn, true, "Movimiento "+txn.Folio), Date: date, Type: kind, Amount: Round2(txn.Amount),
			Category: txn.Category, Concept: firstNonEmpty(txn.Desc, txn.Category), ProjectID: idPtr("project", txn.ProjectID),
		})
	}
}
