package legacy

import (
	"fmt"
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

// balanceTolerance es la diferencia aceptada por redondeos (el sistema anterior guardaba 4 decimales).
const balanceTolerance = 0.05

// numbers reparte folios numéricos únicos: respeta el del respaldo y, si falta o se repite, sigue el mayor.
type numbers struct {
	used map[int]bool
	max  int
}

func newNumbers() *numbers { return &numbers{used: map[int]bool{}} }

func (n *numbers) reserve(folio string) {
	if number, ok := FolioNumber(folio); ok && number > n.max {
		n.max = number
	}
}

// forFolio devuelve el número del folio; si no tiene o ya está usado, uno nuevo (y avisa).
func (n *numbers) forFolio(folio, owner string, log *Log) int {
	if number, ok := FolioNumber(folio); ok && !n.used[number] {
		n.used[number] = true

		return number
	}
	n.max++
	for n.used[n.max] {
		n.max++
	}
	n.used[n.max] = true
	log.Warn(fmt.Sprintf("%s: el folio «%s» no daba un número único; se le asignó el %d.", owner, folio, n.max))

	return n.max
}

func (n *numbers) next() int {
	n.max++
	for n.used[n.max] {
		n.max++
	}
	n.used[n.max] = true

	return n.max
}

func ptr(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func idPtr(kind, legacyID string) *string {
	if legacyID == "" {
		return nil
	}
	id := NewID(kind, legacyID)

	return &id
}

func optionalDate(value string) *time.Time {
	if date, ok := ParseDate(value); ok {
		return &date
	}

	return nil
}

var (
	projectKinds    = map[string]string{"producto": "Productos", "servicio": "Servicios"}
	projectStatuses = map[string]string{"activo": "Activo", "pausado": "Pausado", "completado": "Completado", "cancelado": "Cancelado"}
	quoteStatuses   = map[string]string{"borrador": "Borrador", "enviada": "Enviada", "aceptada": "Aceptada", "rechazada": "Rechazada", "convertida": "Convertida en venta"}
)

// BuildPlan traduce un respaldo ya limpio a las filas de la base. No escribe nada.
// Si el resultado dejaría datos distintos a los del respaldo, los motivos quedan en log.Blockers().
func BuildPlan(backup *entities.LegacyBackup, log *Log) (*entities.Plan, entities.Report) {
	plan := &entities.Plan{}
	plan.Settings = buildSettings(backup.Meta)

	clientNumbers, supplierNumbers, projectNumbers, productNumbers := newNumbers(), newNumbers(), newNumbers(), newNumbers()
	for _, item := range backup.Clients {
		clientNumbers.reserve(item.Folio)
	}
	for _, item := range backup.Suppliers {
		supplierNumbers.reserve(item.Folio)
	}
	for _, item := range backup.Projects {
		projectNumbers.reserve(item.Folio)
	}
	for _, item := range backup.Products {
		productNumbers.reserve(item.Folio)
	}

	for _, item := range backup.Clients {
		plan.Clients = append(plan.Clients, entities.ClientRow{
			ID: NewID("client", item.ID), Number: clientNumbers.forFolio(item.Folio, "Cliente "+item.Name, log), Name: item.Name,
			Contact: ptr(item.Contact), Phone: ptr(item.Phone), Email: ptr(item.Email), RFC: ptr(item.RFC),
			Address: ptr(item.Address), Notes: ptr(item.Notes), CreatedAt: ParseTimestamp(item.CreatedAt),
		})
	}
	for _, item := range backup.Suppliers {
		plan.Suppliers = append(plan.Suppliers, entities.SupplierRow{
			ID: NewID("supplier", item.ID), Number: supplierNumbers.forFolio(item.Folio, "Proveedor "+item.Name, log), Name: item.Name,
			Contact: ptr(item.Contact), Phone: ptr(item.Phone), Email: ptr(item.Email), RFC: ptr(item.RFC),
			Notes: ptr(item.Notes), CreatedAt: ParseTimestamp(item.CreatedAt),
		})
	}
	for _, item := range backup.Projects {
		kind, status := projectKinds[item.Type], projectStatuses[item.Status]
		if kind == "" {
			log.Warn(fmt.Sprintf("Proyecto %s: tipo «%s» desconocido, se usó Productos.", item.Name, item.Type))
			kind = "Productos"
		}
		if status == "" {
			log.Warn(fmt.Sprintf("Proyecto %s: estado «%s» desconocido, se usó Activo.", item.Name, item.Status))
			status = "Activo"
		}
		plan.Projects = append(plan.Projects, entities.ProjectRow{
			ID: NewID("project", item.ID), Number: projectNumbers.forFolio(item.Folio, "Proyecto "+item.Name, log), Name: item.Name,
			Kind: kind, Status: status, ClientID: idPtr("client", item.ClientID), IncomeGoal: Round2(item.Goal),
			StartDate: optionalDate(item.StartDate), TargetDate: optionalDate(item.EndDate), Notes: ptr(item.Desc),
			CreatedAt: ParseTimestamp(item.CreatedAt),
		})
	}
	for _, item := range backup.Products {
		plan.Products = append(plan.Products, entities.ProductRow{
			ID: NewID("product", item.ID), Number: productNumbers.forFolio(item.Folio, "Producto "+item.Name, log), Name: item.Name,
			SKU: ptr(item.SKU), Unit: item.Unit, Stock: Round3(item.Stock), MinimumStock: Round3(item.Min),
			Cost: Round2(item.Cost), Price: Round2(item.Price), ProjectID: idPtr("project", item.ProjectID),
			CreatedAt: ParseTimestamp(item.CreatedAt),
		})
	}

	for _, quote := range backup.Quotes {
		plan.Quotations = append(plan.Quotations, buildQuotation(quote, log))
	}

	ledger := newLedger(backup, log)
	quoteBySale := map[string]*string{}
	for _, quote := range backup.Quotes {
		if quote.SaleID != "" {
			quoteBySale[quote.SaleID] = idPtr("quote", quote.ID)
		}
	}
	for _, sale := range backup.Sales {
		plan.Sales = append(plan.Sales, ledger.sale(sale, quoteBySale[sale.ID], plan))
	}
	ledger.purchases(backup, plan)
	ledger.credits(backup, plan)
	plan.InventoryMovements = buildInventory(backup, log)
	ledger.manual(plan)
	plan.Categories = buildCategories(backup, plan)

	checkBalance(backup, plan, log)
	if len(backup.Orders) > 0 {
		log.Warn(fmt.Sprintf("%d orden(es) de compra no se migraron: el sistema nuevo no maneja órdenes de compra (sus compras y existencias sí quedaron).", len(backup.Orders)))
	}

	return plan, buildReport(plan, log)
}

func buildSettings(meta entities.LegacyMeta) *entities.SettingsRow {
	settings := &entities.SettingsRow{BusinessName: meta.Business, Slogan: meta.Tagline, Theme: meta.Theme}
	if meta.Currency == "MXN" || meta.Currency == "USD" || meta.Currency == "EUR" {
		settings.Currency = meta.Currency
	}
	if settings.BusinessName == "" && settings.Slogan == "" && settings.Currency == "" && settings.Theme == "" {
		return nil
	}

	return settings
}

func buildQuotation(quote entities.LegacyQuote, log *Log) entities.QuotationRow {
	date, _ := ParseDate(quote.Date)
	status := quoteStatuses[quote.Status]
	if status == "" {
		log.Warn(fmt.Sprintf("Cotización %s: estado «%s» desconocido, quedó como Borrador.", quote.Folio, quote.Status))
		status = "Borrador"
	}
	row := entities.QuotationRow{
		ID: NewID("quote", quote.ID), Folio: quote.Folio, Date: date, ClientID: idPtr("client", quote.ClientID),
		ClientName: quote.ClientName, ValidityDays: quote.Validez, IVARate: Round2(quote.IVARate), Status: status,
		Notes: ptr(quote.Notes), SaleID: idPtr("sale", quote.SaleID), CreatedAt: ParseTimestamp(quote.CreatedAt),
	}
	for _, item := range quote.Items {
		row.Lines = append(row.Lines, entities.QuotationLineRow{
			Description: item.Desc, Quantity: Round3(item.Qty), UnitPrice: Round2(item.Price), ProductID: idPtr("product", item.ProductID),
		})
	}

	return row
}

func buildInventory(backup *entities.LegacyBackup, log *Log) []entities.InventoryMovementRow {
	sales := map[string]bool{}
	for _, sale := range backup.Sales {
		sales[sale.ID] = true
	}
	purchases := map[string]bool{}
	for _, move := range backup.SupMoves {
		purchases[move.ID] = true
	}

	var rows []entities.InventoryMovementRow
	net := map[string]float64{}
	for index, move := range backup.Stock {
		date, _ := ParseDate(move.Date)
		row := entities.InventoryMovementRow{
			Number: index + 1, ProductID: NewID("product", move.ProductID), Date: date, Quantity: Round3(move.Qty), Note: ptr(move.Note),
		}
		sign := -1.0
		row.Type = "Salida"
		if move.Type == "entrada" {
			row.Type, sign = "Entrada", 1
		}
		net[move.ProductID] += sign * Round3(move.Qty)
		if sales[move.Ref] {
			row.SaleID = idPtr("sale", move.Ref)
		}
		if strings.HasPrefix(move.Ref, "sup:") && purchases[strings.TrimPrefix(move.Ref, "sup:")] {
			row.PurchaseID = idPtr("purchase", strings.TrimPrefix(move.Ref, "sup:"))
		}
		rows = append(rows, row)
	}

	for _, product := range backup.Products {
		if math.Abs(net[product.ID]-Round3(product.Stock)) > 0.001 {
			log.Warn(fmt.Sprintf("%s: la existencia guardada (%v) no coincide con sus movimientos (%v).", product.Name, Round3(product.Stock), net[product.ID]))
		}
	}

	return rows
}

func buildCategories(backup *entities.LegacyBackup, plan *entities.Plan) []entities.CategoryRow {
	var rows []entities.CategoryRow
	seen := map[string]bool{}
	add := func(kind, name string) {
		if name != "" && !seen[kind+":"+name] {
			seen[kind+":"+name] = true
			rows = append(rows, entities.CategoryRow{Type: kind, Name: name})
		}
	}
	for _, name := range backup.Meta.IncomeCats {
		add("Ingreso", name)
	}
	for _, name := range backup.Meta.ExpenseCats {
		add("Egreso", name)
	}
	for _, txn := range plan.Transactions {
		add(txn.Type, txn.Category)
	}

	return rows
}

// checkBalance exige que el libro de ingresos y egresos no cambie: ni los totales de cada lado ni
// el número de movimientos. Si cambia, no se migra (un ingreso perdido no se compensa con un egreso perdido).
func checkBalance(backup *entities.LegacyBackup, plan *entities.Plan, log *Log) {
	var incomeBefore, expenseBefore, incomeAfter, expenseAfter float64
	for _, txn := range backup.Txns {
		if txn.Type == "ingreso" {
			incomeBefore += txn.Amount
		} else {
			expenseBefore += txn.Amount
		}
	}
	for _, txn := range plan.Transactions {
		if txn.Type == "Ingreso" {
			incomeAfter += txn.Amount
		} else {
			expenseAfter += txn.Amount
		}
	}

	if math.Abs(incomeBefore-incomeAfter) > balanceTolerance || math.Abs(expenseBefore-expenseAfter) > balanceTolerance || len(backup.Txns) != len(plan.Transactions) {
		log.Block(fmt.Sprintf("El libro de ingresos y egresos cambiaría: antes %d movimientos (ingresos %.2f, egresos %.2f), después %d (ingresos %.2f, egresos %.2f). No se migró nada.",
			len(backup.Txns), incomeBefore, expenseBefore, len(plan.Transactions), incomeAfter, expenseAfter))
	}
}

func buildReport(plan *entities.Plan, log *Log) entities.Report {
	payments := 0
	for _, sale := range plan.Sales {
		payments += len(sale.Payments)
	}
	counts := []entities.Count{
		{Label: "Clientes", Count: len(plan.Clients)},
		{Label: "Proveedores", Count: len(plan.Suppliers)},
		{Label: "Proyectos", Count: len(plan.Projects)},
		{Label: "Productos de inventario", Count: len(plan.Products)},
		{Label: "Movimientos de inventario", Count: len(plan.InventoryMovements)},
		{Label: "Cotizaciones", Count: len(plan.Quotations)},
		{Label: "Ventas", Count: len(plan.Sales)},
		{Label: "Abonos de ventas", Count: payments},
		{Label: "Compras a proveedores", Count: len(plan.Purchases)},
		{Label: "Pagos a proveedores", Count: len(plan.SupplierPayments)},
		{Label: "Créditos", Count: len(plan.Credits)},
		{Label: "Movimientos de Ingresos y Egresos", Count: len(plan.Transactions)},
	}

	return entities.Report{Counts: counts, Cleanups: log.Cleanups(), Warnings: log.Warnings()}
}
