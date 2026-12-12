package legacy

import (
	"fmt"
	"math"
	"strings"

	"AlsaMedic-Api/src/features/credits/domain/entities"
	migration "AlsaMedic-Api/src/features/migrations/domain/entities"
)

func cleanSales(source, backup *migration.LegacyBackup, clientIDs, projectIDs, productIDs map[string]bool, log *Log) {
	keys := newUniqueKeys()
	paymentIDs := map[string]bool{}

	for _, sale := range source.Sales {
		sale.ID, sale.Folio = strings.TrimSpace(sale.ID), strings.TrimSpace(sale.Folio)
		if sale.Folio == "" {
			log.Block("Hay una venta sin folio; la base lo exige.")
			continue
		}
		if !keys.accept("Ventas", sale.ID, sale.Folio, log) {
			continue
		}
		sale.Date = clean(sale.Date, log)
		if !validDate(sale.Date) {
			log.Block(fmt.Sprintf("Venta %s: su fecha «%s» no es válida.", sale.Folio, sale.Date))
			continue
		}
		owner := "Venta " + sale.Folio
		sale.ClientID = known(sale.ClientID, clientIDs, owner, "su cliente", log)
		if sale.ClientID == "" {
			log.Block(owner + ": no tiene un cliente registrado y la base lo exige.")
			continue
		}
		sale.ProjectID = known(sale.ProjectID, projectIDs, owner, "su proyecto", log)
		sale.Quote = clean(sale.Quote, log)
		sale.Notes = cleanNote(sale.Notes, log)

		items := make([]migration.LegacySaleItem, 0, len(sale.Items))
		for _, item := range sale.Items {
			if !ValidMoney(item.Price) {
				log.Block(owner + ": un renglón tiene un precio negativo o inválido; omitirlo cambiaría lo que debe el cliente.")
				continue
			}
			if !PositiveQuantity(item.Qty) {
				log.Warn(owner + ": se quitó un renglón sin cantidad.")
				log.Fixed("Renglones con cantidad o precio inválidos quitados")

				continue
			}
			warnPrecision(item.Price, owner, log)
			item.Desc = Text(item.Desc, "Sin descripción", log)
			item.Kind = strings.ToLower(clean(item.Kind, log))
			item.ProductID = known(item.ProductID, productIDs, owner, "un producto", log)
			items = append(items, item)
		}
		sale.Items = items

		movs := make([]migration.LegacySaleMovement, 0, len(sale.Movs))
		for _, mov := range sale.Movs {
			mov.ID = strings.TrimSpace(mov.ID)
			mov.Type = strings.ToLower(clean(mov.Type, log))
			if mov.Type != "" && mov.Type != "abono" {
				log.Block(fmt.Sprintf("%s: hay un movimiento de tipo \"%s\" (¿devolución o nota de crédito?); omitirlo cambiaría lo que debe el cliente.", owner, mov.Type))
				continue
			}
			mov.Date = clean(mov.Date, log)
			if RoundsToZero(mov.Amount) {
				log.Warn(owner + ": se quitó un abono de monto 0.")
				log.Fixed("Abonos con monto, fecha o id inválidos quitados")

				continue
			}
			if !PositiveMoney(mov.Amount) || !validDate(mov.Date) || !ValidKey(mov.ID) || paymentIDs[mov.ID] {
				log.Block(owner + ": hay un abono con monto, fecha o id inválidos o repetidos; omitirlo cambiaría lo que debe el cliente.")
				continue
			}
			paymentIDs[mov.ID] = true
			mov.Method = clean(mov.Method, log)
			mov.Ref = clean(mov.Ref, log)
			mov.Note = cleanNote(mov.Note, log)
			movs = append(movs, mov)
		}
		sale.Movs = movs
		backup.Sales = append(backup.Sales, sale)
	}
}

func cleanQuotes(source, backup *migration.LegacyBackup, clientIDs, productIDs map[string]bool, log *Log) {
	keys := newUniqueKeys()
	saleIDs := map[string]bool{}
	for _, sale := range backup.Sales {
		saleIDs[sale.ID] = true
	}
	usedSales := map[string]bool{}

	for _, quote := range source.Quotes {
		quote.ID, quote.Folio = strings.TrimSpace(quote.ID), strings.TrimSpace(quote.Folio)
		if quote.Folio == "" {
			log.Block("Hay una cotización sin folio; la base lo exige.")
			continue
		}
		if !keys.accept("Cotizaciones", quote.ID, quote.Folio, log) {
			continue
		}
		quote.Date = clean(quote.Date, log)
		if !validDate(quote.Date) {
			log.Warn(fmt.Sprintf("Cotización %s: su fecha «%s» no es válida; se omitió.", quote.Folio, quote.Date))
			continue
		}
		owner := "Cotización " + quote.Folio
		quote.ClientID = known(quote.ClientID, clientIDs, owner, "su cliente", log)
		quote.ClientName = Text(quote.ClientName, "Sin nombre", log)
		quote.Status = strings.ToLower(clean(quote.Status, log))
		quote.Notes = cleanNote(quote.Notes, log)
		if quote.Validez <= 0 {
			quote.Validez = 15
		}
		if !finite(quote.IVARate) || quote.IVARate < 0 || quote.IVARate > 999 {
			quote.IVARate = 0
		}
		quote.SaleID = known(quote.SaleID, saleIDs, owner, "su venta", log)
		if quote.SaleID != "" && usedSales[quote.SaleID] {
			log.Warn(owner + ": su venta ya está enlazada a otra cotización; se quitó el enlace.")
			quote.SaleID = ""
		}
		if quote.SaleID != "" {
			usedSales[quote.SaleID] = true
		}

		items := make([]migration.LegacyQuoteItem, 0, len(quote.Items))
		for _, item := range quote.Items {
			if !PositiveQuantity(item.Qty) || !ValidMoney(item.Price) {
				log.Warn(owner + ": se quitó un renglón con cantidad o precio inválidos.")
				log.Fixed("Renglones con cantidad o precio inválidos quitados")

				continue
			}
			warnPrecision(item.Price, owner, log)
			item.Desc = Text(item.Desc, "Sin descripción", log)
			item.ProductID = known(item.ProductID, productIDs, owner, "un producto", log)
			items = append(items, item)
		}
		quote.Items = items
		backup.Quotes = append(backup.Quotes, quote)
	}
}

func cleanPurchases(source, backup *migration.LegacyBackup, supplierIDs, projectIDs, productIDs map[string]bool, log *Log) {
	keys := newUniqueKeys()

	for _, move := range source.SupMoves {
		move.ID, move.SupplierID = strings.TrimSpace(move.ID), strings.TrimSpace(move.SupplierID)
		if !keys.accept("Compras", move.ID, "", log) {
			continue
		}
		move.Type = strings.ToLower(clean(move.Type, log))
		if move.Type != "" && move.Type != "compra" {
			log.Block(fmt.Sprintf("Proveedores: hay un movimiento de tipo \"%s\" y esta migración solo conoce compras; sus pagos se tendrían que capturar a mano.", move.Type))
			continue
		}
		move.Date = clean(move.Date, log)
		if !supplierIDs[strings.TrimSpace(move.SupplierID)] || !validDate(move.Date) {
			log.Block(fmt.Sprintf("Una compra del %s apunta a un proveedor que no existe o tiene fecha inválida.", move.Date))
			continue
		}
		move.Concept = firstNonEmpty(clean(move.Concept, log), clean(move.Note, log), "Compra")
		move.Note = clean(move.Note, log)
		move.ProjectID = known(move.ProjectID, projectIDs, "Compra del "+move.Date, "su proyecto", log)
		for _, amount := range []*float64{&move.Subtotal, &move.Shipping, &move.IVA, &move.RetIVA, &move.RetISR} {
			if !ValidMoney(*amount) {
				log.Block("Compra del " + move.Date + ": tiene un importe negativo o inválido; ajustarlo cambiaría lo que se debe al proveedor.")
				*amount = 0
			}
		}

		items := make([]migration.LegacySupplierItem, 0, len(move.Items))
		for _, item := range move.Items {
			product := known(item.ProductID, productIDs, "Compra del "+move.Date, "un producto", log)
			if product == "" || !PositiveQuantity(item.Qty) {
				log.Warn("Compra del " + move.Date + ": un renglón sin producto de inventario o sin cantidad no se migró (la base exige un producto).")
				log.Fixed("Renglones de compra sin producto o cantidad omitidos")

				continue
			}
			item.ProductID = product
			item.Desc = Text(item.Desc, "Sin descripción", log)
			items = append(items, item)
		}
		move.Items = items
		backup.SupMoves = append(backup.SupMoves, move)
	}
}

func cleanCredits(source, backup *migration.LegacyBackup, log *Log) {
	keys := newUniqueKeys()
	paymentIDs := map[string]bool{}

	for _, credit := range source.Credits {
		credit.ID, credit.Folio = strings.TrimSpace(credit.ID), strings.TrimSpace(credit.Folio)
		if !keys.accept("Créditos", credit.ID, credit.Folio, log) {
			continue
		}
		credit.StartDate = clean(credit.StartDate, log)
		if !PositiveMoney(credit.Amount) || !validDate(credit.StartDate) {
			log.Warn(fmt.Sprintf("Crédito %s: monto o fecha de inicio inválidos; se omitió.", credit.Folio))
			continue
		}
		if credit.Term > maxTermMonths || credit.Rate > maxAnnualRate || !ValidMoney(credit.TotalToPay) {
			log.Block(fmt.Sprintf("Crédito %s: plazo (máximo %d meses), tasa (máximo %v%%) o total a pagar fuera de rango.", credit.Folio, maxTermMonths, maxAnnualRate))
			continue
		}
		if credit.Term <= 0 {
			log.Warn(fmt.Sprintf("Crédito %s: el plazo era inválido; se usó 1 mes.", credit.Folio))
			log.Fixed("Plazos de crédito inválidos corregidos")
			credit.Term = 1
		}
		credit.Creditor = Text(credit.Creditor, "Sin nombre", log)
		credit.Mode = strings.ToLower(clean(credit.Mode, log))
		credit.Note = cleanNote(credit.Note, log)
		if !finite(credit.Rate) || credit.Rate < 0 {
			credit.Rate = 0
		}
		// Un crédito "por tasa" guardaba el total en 0: se calcula para que la cuota no salga en 0.
		if !(credit.TotalToPay > 0) {
			credit.TotalToPay = entities.CalculateCredit(credit.Amount, entities.MethodRate, credit.Rate, 0, credit.Term).TotalToPay
			log.Fixed("Totales a pagar de créditos calculados (venían en 0)")
		}

		payments := make([]migration.LegacyCreditPayment, 0, len(credit.Payments))
		for _, payment := range credit.Payments {
			payment.ID = strings.TrimSpace(payment.ID)
			payment.Date = clean(payment.Date, log)
			if RoundsToZero(payment.Amount) {
				log.Warn(fmt.Sprintf("Crédito %s: se quitó un pago de monto 0.", credit.Folio))
				log.Fixed("Pagos de crédito inválidos quitados")

				continue
			}
			if !PositiveMoney(payment.Amount) || !validDate(payment.Date) || !ValidKey(payment.ID) || paymentIDs[payment.ID] {
				log.Block(fmt.Sprintf("Crédito %s: hay un pago con monto, fecha o id inválidos o repetidos; omitirlo cambiaría lo que se debe.", credit.Folio))
				continue
			}
			paymentIDs[payment.ID] = true
			payment.Note = cleanNote(payment.Note, log)
			payments = append(payments, payment)
		}
		credit.Payments = payments
		backup.Credits = append(backup.Credits, credit)
	}
}

func cleanStock(source, backup *migration.LegacyBackup, productIDs map[string]bool, log *Log) {
	keys := newUniqueKeys()

	for _, move := range source.Stock {
		move.ID, move.ProductID = strings.TrimSpace(move.ID), strings.TrimSpace(move.ProductID)
		if !keys.accept("Movimientos de inventario", move.ID, "", log) {
			continue
		}
		move.Type = strings.ToLower(clean(move.Type, log))
		move.Date = clean(move.Date, log)
		if !productIDs[strings.TrimSpace(move.ProductID)] || !PositiveQuantity(move.Qty) || !validDate(move.Date) || (move.Type != "entrada" && move.Type != "salida") {
			log.Warn(fmt.Sprintf("Se omitió un movimiento de inventario inválido (producto %s, %s).", move.ProductID, move.Date))
			log.Fixed("Movimientos de inventario inválidos quitados")

			continue
		}
		move.Note = clean(move.Note, log)
		move.Ref = clean(move.Ref, log)
		backup.Stock = append(backup.Stock, move)
	}
}

func cleanTransactions(source, backup *migration.LegacyBackup, projectIDs map[string]bool, log *Log) {
	abonos := map[string]bool{}
	for _, sale := range backup.Sales {
		for _, mov := range sale.Movs {
			abonos[sale.ID+"|"+mov.ID] = true
		}
	}
	purchases := map[string]bool{}
	for _, move := range backup.SupMoves {
		purchases[move.ID] = true
	}
	creditIDs := map[string]bool{}
	paymentIDs := map[string]bool{}
	for _, credit := range backup.Credits {
		creditIDs[credit.ID] = true
		for _, payment := range credit.Payments {
			paymentIDs[payment.ID] = true
		}
	}
	refExists := func(ref string) bool {
		switch {
		case strings.Contains(ref, "|"):
			return abonos[ref]
		case strings.HasPrefix(ref, "sup:"):
			return purchases[strings.TrimPrefix(ref, "sup:")]
		case strings.HasPrefix(ref, "cred:"):
			return creditIDs[strings.TrimPrefix(ref, "cred:")]
		case strings.HasPrefix(ref, "credpay:"):
			return paymentIDs[strings.TrimPrefix(ref, "credpay:")]
		}

		return false
	}

	keys := newUniqueKeys()
	for _, txn := range source.Txns {
		txn.ID, txn.Folio = strings.TrimSpace(txn.ID), strings.TrimSpace(txn.Folio)
		if !keys.accept("Movimientos del libro", txn.ID, txn.Folio, log) {
			log.Block(fmt.Sprintf("El movimiento %s tiene un id o folio repetido; omitirlo cambiaría el balance.", txn.Folio))
			continue
		}
		txn.Type = strings.ToLower(clean(txn.Type, log))
		txn.Date = clean(txn.Date, log)
		invalid := !validDate(txn.Date) || (txn.Type != "ingreso" && txn.Type != "egreso") || !PositiveMoney(txn.Amount)
		if invalid {
			if finite(txn.Amount) && Round2(txn.Amount) != 0 {
				log.Block(fmt.Sprintf("El movimiento %s (%s) tiene monto, fecha o tipo inválidos; omitirlo cambiaría el balance.", txn.Folio, txn.Desc))
			} else {
				log.Warn(fmt.Sprintf("Se omitió el movimiento %s: su monto es 0.", txn.Folio))
			}
			log.Fixed("Movimientos del libro inválidos quitados")

			continue
		}

		txn.Category = Text(txn.Category, map[string]string{"ingreso": "Otros ingresos", "egreso": "Otros egresos"}[txn.Type], log)
		txn.Desc = clean(txn.Desc, log)
		txn.ProjectID = known(txn.ProjectID, projectIDs, "Movimiento "+txn.Folio, "su proyecto", log)
		txn.Ref = clean(txn.Ref, log)
		if txn.Ref != "" && !refExists(txn.Ref) {
			log.Warn(fmt.Sprintf("Movimiento %s: su origen (%s) ya no existe; se importó sin enlace.", txn.Folio, txn.Ref))
			log.Fixed("Enlaces del libro a registros que no existen quitados")
			txn.Ref = ""
		}
		backup.Txns = append(backup.Txns, txn)
	}
}

const (
	// maxTermMonths acota la tabla de amortización: 50 años, como en la API de créditos.
	maxTermMonths = 600
	// maxAnnualRate es lo que cabe en annual_rate NUMERIC(7,4).
	maxAnnualRate = 999.9999
)

// warnPrecision avisa si un precio tenía más de 2 decimales: la base guarda centavos y el total cambiaría.
func warnPrecision(price float64, owner string, log *Log) {
	if math.Abs(price-Round2(price)) > 1e-9 {
		log.Warn(fmt.Sprintf("%s: un precio con más de 2 decimales (%v) se redondeó a centavos; el total puede variar unos centavos.", owner, price))
	}
}
