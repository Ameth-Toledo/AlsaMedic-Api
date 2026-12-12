package legacy

import (
	"math"
	"strings"
	"testing"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

func TestBuildPlanCatalogs(t *testing.T) {
	plan, _, log := build(t, nil)

	if len(plan.Clients) != 2 || plan.Clients[0].Number != 1 || plan.Clients[0].Name != "DR. PRUEBA" || plan.Clients[0].Email != nil {
		t.Errorf("clientes mal traducidos: %+v", plan.Clients)
	}
	if plan.Clients[1].Email == nil || *plan.Clients[1].Email != "uno@demo.example" || *plan.Clients[1].RFC != "ABC010101AB1" {
		t.Errorf("el correo y el RFC deben conservarse: %+v", plan.Clients[1])
	}
	if project := plan.Projects[0]; project.Kind != "Productos" || project.Status != "Activo" || project.ClientID == nil || project.IncomeGoal != 5000 || project.TargetDate != nil {
		t.Errorf("proyecto mal traducido: %+v", project)
	}
	if product := plan.Products[1]; product.Number != 4 || product.Stock != 0 || product.SKU == nil || *product.SKU != "J-5" {
		t.Errorf("producto mal traducido: %+v", product)
	}
	if plan.Settings == nil || plan.Settings.BusinessName != "CLINICA DEMO" || plan.Settings.Currency != "MXN" || plan.Settings.Theme != "light" {
		t.Errorf("configuración mal traducida: %+v", plan.Settings)
	}
	if len(log.Blockers()) != 0 {
		t.Errorf("el ejemplo no debe bloquearse: %v", log.Blockers())
	}
}

func TestBuildPlanIDsAreStable(t *testing.T) {
	first, _, _ := build(t, nil)
	second, _, _ := build(t, nil)

	if first.Clients[0].ID != second.Clients[0].ID || first.Sales[0].ID != second.Sales[0].ID {
		t.Error("migrar dos veces el mismo respaldo debe dar los mismos UUID")
	}
	if NewID("client", "c1") == NewID("supplier", "c1") {
		t.Error("el tipo de registro debe cambiar el UUID")
	}
	if id := NewID("client", "c1"); len(id) != 36 || id[14] != '5' {
		t.Errorf("UUID v5 mal formado: %s", id)
	}
}

func TestBuildPlanSalesAndPayments(t *testing.T) {
	plan, _, _ := build(t, nil)
	first, second := plan.Sales[0], plan.Sales[1]

	if first.Folio != "VTA-0001" || first.QuotationID == nil || *first.QuotationID != NewID("quote", "q1") {
		t.Errorf("la venta debe enlazar su cotización: %+v", first)
	}
	if second.QuotationID != nil || second.ProjectID != nil {
		t.Errorf("la venta 2 no tiene cotización ni proyecto: %+v", second)
	}
	if len(first.Payments) != 2 || first.Payments[1].Method != "Transferencia" || first.Payments[1].Reference == nil {
		t.Errorf("pagos mal traducidos: %+v", first.Payments)
	}
	if second.Concepts[1].Type != "Servicio" {
		t.Errorf("el tipo de concepto debe conservarse: %+v", second.Concepts)
	}

	byPayment := map[string]entities.TransactionRow{}
	for _, txn := range plan.Transactions {
		if txn.SalePaymentID != nil {
			byPayment[*txn.SalePaymentID] = txn
		}
	}
	linked := byPayment[first.Payments[0].ID]
	if linked.Number != 1 || linked.Amount != 400 || linked.Concept != "Abono VTA-0001" || !linked.Automatic || linked.ProjectID == nil {
		t.Errorf("el abono debe generar su ingreso con el número MOV- original: %+v", linked)
	}
}

func TestBuildPlanPurchasesAndSupplierPayments(t *testing.T) {
	plan, _, _ := build(t, nil)

	if len(plan.Purchases) != 2 || plan.Purchases[0].Tax != 160 || len(plan.Purchases[0].Items) != 1 || plan.Purchases[1].Items != nil {
		t.Fatalf("compras mal traducidas: %+v", plan.Purchases)
	}
	if len(plan.SupplierPayments) != 1 || plan.SupplierPayments[0].Amount != 1160 || plan.SupplierPayments[0].Method != "Transferencia" {
		t.Fatalf("solo la compra pagada genera pago: %+v", plan.SupplierPayments)
	}

	paymentID := plan.SupplierPayments[0].ID
	for _, txn := range plan.Transactions {
		if txn.SupplierPaymentID != nil && *txn.SupplierPaymentID == paymentID {
			if txn.Number != 4 || txn.Type != "Egreso" || txn.Amount != 1160 || txn.Category != "Compra de inventario" {
				t.Errorf("egreso de la compra mal traducido: %+v", txn)
			}

			return
		}
	}
	t.Error("la compra pagada debe tener su egreso en el libro")
}

func TestBuildPlanCredits(t *testing.T) {
	plan, _, _ := build(t, nil)
	credit := plan.Credits[0]

	if credit.Number != 1 || credit.Method != "fixed" || credit.TotalToPay != 2400 || credit.Installment != 600 || credit.TotalInterest != 400 || len(credit.Installments) != 4 {
		t.Errorf("crédito mal calculado: %+v", credit)
	}
	payment := credit.Payments[0]
	if payment.Principal+payment.Interest != payment.Amount || payment.Principal != 600 || payment.Interest != 100 {
		t.Errorf("capital + interés debe sumar el monto: %+v", payment)
	}

	found := map[string]bool{}
	for _, txn := range plan.Transactions {
		if txn.CreditID != nil && txn.Category == "Crédito recibido" {
			found["income"] = true
		}
		if txn.CreditPaymentID != nil && txn.Category == "Pago de crédito" && txn.Type == "Egreso" {
			found["payment"] = true
		}
	}
	if !found["income"] || !found["payment"] {
		t.Errorf("el crédito debe tener su ingreso y su pago en el libro: %v", found)
	}
}

func TestBuildPlanLedgerKeepsBalance(t *testing.T) {
	plan, report, log := build(t, nil)

	balance := 0.0
	numbers := map[int]bool{}
	for _, txn := range plan.Transactions {
		if numbers[txn.Number] {
			t.Errorf("el número %d está repetido", txn.Number)
		}
		numbers[txn.Number] = true
		if txn.Type == "Ingreso" {
			balance += txn.Amount
		} else {
			balance -= txn.Amount
		}
	}
	// 400+200+300+2000 ingresos; 1160+250+700 egresos.
	if math.Abs(balance-790) > 0.01 || len(plan.Transactions) != 7 {
		t.Errorf("balance = %v con %d movimientos", balance, len(plan.Transactions))
	}
	if len(log.Blockers()) != 0 {
		t.Errorf("no debe bloquearse: %v", log.Blockers())
	}
	joined := strings.Join(report.Warnings, "\n")
	if !strings.Contains(joined, "1 orden(es) de compra no se migraron") {
		t.Errorf("debe avisar de las órdenes de compra: %v", report.Warnings)
	}
	if !strings.Contains(joined, "método de pago") {
		t.Errorf("debe avisar que los pagos de proveedor no traían método: %v", report.Warnings)
	}
}

func TestBuildPlanQuotationsAndInventory(t *testing.T) {
	plan, _, _ := build(t, nil)

	if first := plan.Quotations[0]; first.Folio != "COT-01" || first.Status != "Convertida en venta" || first.SaleID == nil || first.ValidityDays != 15 {
		t.Errorf("cotización mal traducida: %+v", first)
	}
	if draft := plan.Quotations[1]; draft.Status != "Borrador" || draft.ClientID != nil || draft.IVARate != 16 || draft.Lines[0].ProductID != nil {
		t.Errorf("cotización borrador mal traducida: %+v", draft)
	}
	if len(plan.InventoryMovements) != 3 {
		t.Fatalf("movimientos de inventario = %d", len(plan.InventoryMovements))
	}
	sale := plan.InventoryMovements[1]
	if sale.Type != "Salida" || sale.Quantity != 4 || sale.SaleID == nil || *sale.SaleID != NewID("sale", "sale1") {
		t.Errorf("la salida debe enlazar su venta: %+v", sale)
	}
	if plan.InventoryMovements[0].SaleID != nil || plan.InventoryMovements[0].PurchaseID != nil {
		t.Error("la existencia inicial no se enlaza a nada")
	}
}

func TestBuildPlanBlocksWhenBalanceWouldChange(t *testing.T) {
	_, _, log := build(t, func(backup *entities.LegacyBackup) {
		backup.SupMoves[0].Subtotal = 900
	})

	if len(log.Blockers()) != 1 || !strings.Contains(log.Blockers()[0], "libro de ingresos y egresos cambiaría") {
		t.Errorf("debe bloquear si el libro cambia: %v", log.Blockers())
	}
}

func TestBuildPlanBlocksWhenEachSideOfTheLedgerChanges(t *testing.T) {
	// Los ingresos y los egresos se comparan por separado: un cambio de sentido no se compensa.
	_, _, log := build(t, func(backup *entities.LegacyBackup) {
		backup.Txns[0].Amount = 400
		backup.Txns[4].Amount = 250
		backup.Txns = append(backup.Txns[:0:0], backup.Txns...)
		backup.Txns[4].Type = "ingreso"
		backup.Txns[0].Type = "egreso"
	})

	if len(log.Blockers()) == 0 {
		t.Error("cambiar el sentido de dos movimientos debe bloquear aunque el neto parezca cercano")
	}
}

func TestBuildPlanBlocksSaleWithoutClient(t *testing.T) {
	_, _, log := build(t, func(backup *entities.LegacyBackup) {
		backup.Sales[1].ClientID = "fantasma"
	})

	if !strings.Contains(strings.Join(log.Blockers(), "\n"), "no tiene un cliente registrado") {
		t.Errorf("debe bloquear una venta sin cliente: %v", log.Blockers())
	}
}
