package docs

import (
	authrequest "AlsaMedic-Api/src/features/auth/application/dtos/request"
	bankrequest "AlsaMedic-Api/src/features/bank/application/dtos/request"
	clientrequest "AlsaMedic-Api/src/features/clients/application/dtos/request"
	creditrequest "AlsaMedic-Api/src/features/credits/application/dtos/request"
	dashboardrequest "AlsaMedic-Api/src/features/dashboard/application/dtos/request"
	inventoryrequest "AlsaMedic-Api/src/features/inventory/application/dtos/request"
	migrationrequest "AlsaMedic-Api/src/features/migrations/application/dtos/request"
	peoplerequest "AlsaMedic-Api/src/features/peoples/application/dtos/request"
	projectrequest "AlsaMedic-Api/src/features/projects/application/dtos/request"
	purchaserequest "AlsaMedic-Api/src/features/purchases/application/dtos/request"
	quotationrequest "AlsaMedic-Api/src/features/quotations/application/dtos/request"
	reportsrequest "AlsaMedic-Api/src/features/reports/application/dtos/request"
	salerequest "AlsaMedic-Api/src/features/sales/application/dtos/request"
	settingsrequest "AlsaMedic-Api/src/features/settings/application/dtos/request"
	supplierrequest "AlsaMedic-Api/src/features/suppliers/application/dtos/request"
	taxesrequest "AlsaMedic-Api/src/features/taxes/application/dtos/request"
	transactionrequest "AlsaMedic-Api/src/features/transactions/application/dtos/request"
)

// bodies enlaza cada controlador con el DTO JSON que recibe.
var bodies = map[string]any{
	"Login":                   authrequest.LoginRequest{},
	"Register":                authrequest.RegisterRequest{},
	"ChangePassword":          authrequest.ChangePasswordRequest{},
	"CreateClient":            clientrequest.CreateClientRequest{},
	"UpdateClient":            clientrequest.UpdateClientRequest{},
	"CreateCredit":            creditrequest.CreateCreditRequest{},
	"RegisterCreditPayment":   creditrequest.RegisterCreditPaymentRequest{},
	"CreateProduct":           inventoryrequest.CreateProductRequest{},
	"UpdateProduct":           inventoryrequest.UpdateProductRequest{},
	"RegisterMovement":        inventoryrequest.RegisterMovementRequest{},
	"CreatePeople":            peoplerequest.CreatePeopleRequest{},
	"UpdatePeople":            peoplerequest.UpdatePeopleRequest{},
	"CreateProject":           projectrequest.CreateProjectRequest{},
	"UpdateProject":           projectrequest.UpdateProjectRequest{},
	"CreatePurchase":          purchaserequest.CreatePurchaseRequest{},
	"RegisterSupplierPayment": purchaserequest.RegisterSupplierPaymentRequest{},
	"ChangeQuotationStatus":   quotationrequest.ChangeQuotationStatusRequest{},
	"CreateQuotation":         quotationrequest.CreateQuotationRequest{},
	"UpdateQuotation":         quotationrequest.UpdateQuotationRequest{},
	"ConvertQuotation":        salerequest.ConvertQuotationRequest{},
	"CreateSale":              salerequest.CreateSaleRequest{},
	"UpdateSale":              salerequest.UpdateSaleRequest{},
	"RegisterCreditNote":      salerequest.RegisterCreditNoteRequest{},
	"RegisterPayment":         salerequest.RegisterPaymentRequest{},
	"UpdatePayment":           salerequest.UpdatePaymentRequest{},
	"SaveSettings":            settingsrequest.SaveSettingsRequest{},
	"CreateSupplier":          supplierrequest.CreateSupplierRequest{},
	"UpdateSupplier":          supplierrequest.UpdateSupplierRequest{},
	"CreateTransaction":       transactionrequest.CreateTransactionRequest{},
	"UpdateTransaction":       transactionrequest.UpdateTransactionRequest{},
}

// queries enlaza cada controlador con el DTO de sus parámetros de consulta.
var queries = map[string]any{
	"GetBank":            bankrequest.GetBankQuery{},
	"ImportLegacyBackup": migrationrequest.ImportLegacyBackupQuery{},
	"GetDashboard":       dashboardrequest.GetDashboardQuery{},
	"GetReports":         reportsrequest.GetReportsQuery{},
	"GetTaxes":           taxesrequest.GetTaxesQuery{},
	"ListPurchases":      purchaserequest.ListPurchasesQuery{},
	"ListTransactions":   transactionrequest.ListTransactionsQuery{},
}

// extraQueries son parámetros que el controlador lee a mano, fuera de un DTO.
var extraQueries = map[string][]any{
	"ListMovements": {map[string]any{
		"name": "product_id", "in": "query", "required": false,
		"description": "Solo los movimientos de este producto (UUID).",
		"schema":      map[string]any{"type": "string", "format": "uuid"},
	}},
}

// uploads enlaza cada controlador que recibe un archivo (multipart/form-data) con la descripción de su campo `file`.
var uploads = map[string]string{
	"ImportLegacyBackup": "Respaldo .json del sistema anterior (máximo 10 MB).",
}

// descriptions amplía el resumen de los controladores que necesitan explicarse.
var descriptions = map[string]string{
	"ImportLegacyBackup": "Sube el respaldo `.json` del sistema anterior. La API lo limpia (espacios, vacíos, correos y RFC, importes y fechas, " +
		"referencias que existan), lo separa en clientes, proveedores, proyectos, inventario, cotizaciones, ventas con abonos, compras, " +
		"créditos y libro de ingresos y egresos, y lo guarda en una sola transacción conservando ids y folios (VTA-0010, COT-01…). " +
		"Si algo no cuadra, no se guarda nada y se devuelven los motivos.\n\n" +
		"- `dry_run=true`: solo revisa el archivo y devuelve lo que se migraría.\n" +
		"- `replace=true`: borra antes los datos del negocio que ya haya en la base (usuarios y personas no se tocan). " +
		"Sin esto, una base con datos responde 409.\n\n" +
		"Migrar dos veces el mismo respaldo da los mismos identificadores.",
}

// tags da nombre y descripción en español a cada grupo de rutas.
var tags = []struct{ Key, Name, Description string }{
	{"notifications", "Notificaciones", "Avisos del sistema (stock bajo o agotado). Se reciben en vivo por websocket y quedan guardados."},
	{"ws", "Tiempo real", "Ticket de un solo uso para abrir el websocket GET /ws?ticket=…"},
	{"auth", "Autenticación", "Inicio y cierre de sesión, y alta de usuarios."},
	{"peoples", "Personas", "Datos personales ligados a los usuarios."},
	{"clients", "Clientes", "Catálogo de clientes."},
	{"projects", "Proyectos", "Proyectos con su meta de ingreso y su cliente."},
	{"inventory", "Inventario", "Productos, existencias y movimientos de entrada y salida."},
	{"quotations", "Cotizaciones", "Cotizaciones con renglones e IVA; se convierten en venta desde Ventas."},
	{"sales", "Ventas", "Ventas, abonos y notas de crédito. Descuentan existencia del inventario."},
	{"transactions", "Movimientos", "Libro de ingresos y egresos; los automáticos los genera el sistema."},
	{"suppliers", "Proveedores", "Proveedores y su libro de compras y pagos."},
	{"purchases", "Compras", "Compras a proveedores; entran al inventario y pueden pagarse al momento."},
	{"supplier-payments", "Pagos a proveedores", "Eliminación de pagos a proveedores."},
	{"credits", "Créditos", "Créditos recibidos, su tabla de pagos y abonos."},
	{"settings", "Configuración", "Datos del negocio, moneda, tema y categorías."},
	{"migrations", "Migraciones", "Carga del respaldo del sistema anterior: limpia, separa y guarda los datos en la base."},
	{"bank", "Bancos", "Saldo y cifras bancarias calculadas."},
	{"taxes", "Impuestos", "IVA y retenciones por periodo."},
	{"reports", "Reportes", "Reportes calculados."},
	{"dashboard", "Dashboard", "Cifras del panel principal."},
}

// verbs y nouns arman un resumen en español a partir del nombre del controlador.
var verbs = map[string]string{
	"Create": "Crear", "List": "Listar", "Get": "Obtener", "Update": "Actualizar", "Delete": "Eliminar",
	"Register": "Registrar", "Change": "Cambiar", "Convert": "Convertir", "Save": "Guardar",
}

var nouns = map[string]string{
	"Client": "cliente", "ClientByID": "cliente", "Clients": "clientes",
	"Credit": "crédito", "CreditByID": "crédito", "Credits": "créditos",
	"CreditNote": "nota de crédito", "CreditPayment": "abono a crédito",
	"People": "persona", "PeopleByID": "persona",
	"Product": "producto", "ProductByID": "producto", "Products": "productos",
	"Project": "proyecto", "ProjectByID": "proyecto", "Projects": "proyectos",
	"Purchase": "compra", "PurchaseByID": "compra", "Purchases": "compras",
	"Quotation": "cotización", "QuotationByID": "cotización", "Quotations": "cotizaciones",
	"QuotationStatus": "estado de la cotización",
	"Sale":            "venta", "SaleByID": "venta", "Sales": "ventas",
	"Supplier": "proveedor", "SupplierByID": "proveedor", "Suppliers": "proveedores",
	"SupplierPayment": "pago a proveedor", "SupplierLedger": "libro del proveedor",
	"Transaction": "movimiento", "TransactionByID": "movimiento", "Transactions": "movimientos",
	"Movement": "movimiento de inventario", "Movements": "movimientos de inventario",
	"Payment": "abono a venta", "Categories": "categorías de movimientos",
	"Settings": "configuración", "Bank": "bancos", "Dashboard": "dashboard", "Reports": "reportes", "Taxes": "impuestos",
}

// summaries cubre los controladores cuyo nombre no se traduce con verbo + sustantivo.
var summaries = map[string]string{
	"ChangePassword":    "Cambiar la contraseña del usuario de la sesión",
	"ListNotifications": "Listar notificaciones (?unread=true&limit=N)", "MarkNotificationRead": "Marcar una notificación como leída",
	"MarkAllNotificationsRead": "Marcar todas como leídas", "IssueTicket": "Pedir un ticket para el websocket (válido 30 s, un solo uso)",
	"WebSocket": "Abrir el websocket de notificaciones (requiere ?ticket=)",
	"Login":     "Iniciar sesión", "Logout": "Cerrar sesión", "Me": "Obtener el usuario de la sesión",
	"Register":   "Registrar un usuario",
	"ListPeople": "Listar personas", "GetSupplierLedger": "Obtener el libro del proveedor",
	"ConvertQuotation":   "Convertir una cotización aceptada en venta",
	"RegisterMovement":   "Registrar un movimiento de inventario",
	"ListMovements":      "Listar movimientos de inventario",
	"ImportLegacyBackup": "Migrar el respaldo del sistema anterior (.json)",
}
