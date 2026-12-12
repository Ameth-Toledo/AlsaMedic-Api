package legacy

import (
	"testing"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

// sampleJSON es un respaldo inventado con la forma del que exportaba el sistema anterior.
const sampleJSON = `{
  "meta": {"business": "CLINICA DEMO", "tagline": "Insumos de prueba", "currency": "MXN", "theme": "light",
           "incomeCats": ["Cobro de venta", "Otros ingresos"], "expenseCats": ["Pago a proveedor", "Otros egresos"]},
  "projects": [{"id": "p1", "folio": "PRY-001", "name": "INSUMOS", "type": "producto", "status": "activo", "clientId": "c1",
                "goal": 5000, "startDate": "2026-07-01", "endDate": "", "desc": "", "createdAt": "2026-07-01T00:00:00.000Z"}],
  "clients": [
    {"id": "c1", "folio": "CLI-001", "name": "DR. PRUEBA", "contact": "", "phone": "55 0000 0000", "email": "", "rfc": "", "addr": "Calle 1", "notes": ""},
    {"id": "c2", "folio": "CLI-002", "name": "CLINICA UNO", "contact": "Ana", "phone": "", "email": "uno@demo.example", "rfc": "ABC010101AB1", "addr": "", "notes": "Paga a 30 días"}
  ],
  "suppliers": [
    {"id": "s1", "folio": "PRV-001", "name": "PROVEEDOR UNO"},
    {"id": "s2", "folio": "PRV-002", "name": "PROVEEDOR DOS", "contact": "Luis", "phone": "33 1111 2222"}
  ],
  "products": [
    {"id": "pr1", "folio": "PRD-001", "name": "Guantes", "sku": "", "unit": "pza", "stock": 3, "min": 2, "cost": 100, "price": 150, "projectId": "p1", "createdAt": "2026-07-02T00:00:00.000Z"},
    {"id": "pr2", "folio": "PRD-004", "name": "Jeringas", "sku": "J-5", "unit": "caja", "stock": 0, "min": 0, "cost": 0, "price": 80, "projectId": ""}
  ],
  "stockMoves": [
    {"id": "m1", "productId": "pr1", "type": "entrada", "qty": 10, "date": "2026-08-01", "note": "Existencia inicial", "ref": "init"},
    {"id": "m2", "productId": "pr1", "type": "salida", "qty": 4, "date": "2026-08-10", "note": "Venta VTA-0001", "ref": "sale1"},
    {"id": "m3", "productId": "pr1", "type": "salida", "qty": 3, "date": "2026-08-20", "note": "Venta VTA-0002", "ref": "sale2"}
  ],
  "sales": [
    {"id": "sale1", "folio": "VTA-0001", "quote": "COT-001-01", "clientId": "c1", "projectId": "p1", "date": "2026-08-10",
     "items": [{"desc": "Guantes", "kind": "producto", "productId": "pr1", "qty": 4, "price": 150}],
     "movs": [{"id": "a1", "type": "abono", "amount": 400, "date": "2026-08-10", "method": "Efectivo"},
              {"id": "a2", "type": "abono", "amount": 200, "date": "2026-08-25", "method": "Transferencia", "ref": "R-1", "note": "Resto"}]},
    {"id": "sale2", "folio": "VTA-0002", "clientId": "c2", "date": "2026-08-20", "notes": "Entrega parcial",
     "items": [{"desc": "Guantes", "kind": "producto", "productId": "pr1", "qty": 3, "price": 150}, {"desc": "Instalación", "kind": "servicio", "qty": 1, "price": 500}],
     "movs": [{"id": "a3", "type": "abono", "amount": 300, "date": "2026-08-21", "method": "Efectivo"}]}
  ],
  "txns": [
    {"id": "t1", "folio": "MOV-0001", "date": "2026-08-10", "auto": true, "type": "ingreso", "amount": 400, "category": "Cobro de venta", "desc": "Abono VTA-0001", "projectId": "p1", "ref": "sale1|a1"},
    {"id": "t2", "folio": "MOV-0002", "date": "2026-08-25", "auto": true, "type": "ingreso", "amount": 200, "category": "Cobro de venta", "desc": "Abono VTA-0001", "projectId": "p1", "ref": "sale1|a2"},
    {"id": "t3", "folio": "MOV-0003", "date": "2026-08-21", "auto": true, "type": "ingreso", "amount": 300, "category": "Cobro de venta", "desc": "Abono VTA-0002", "ref": "sale2|a3"},
    {"id": "t4", "folio": "MOV-0004", "date": "2026-08-05", "auto": true, "type": "egreso", "amount": 1160.0016, "category": "Compra de inventario", "desc": "Compra: Guantes · PROVEEDOR UNO", "projectId": "p1", "ref": "sup:sm1"},
    {"id": "t5", "folio": "MOV-0005", "date": "2026-08-12", "auto": false, "type": "egreso", "amount": 250, "category": "Servicios", "desc": ""},
    {"id": "t6", "folio": "MOV-0006", "date": "2026-09-01", "auto": true, "type": "ingreso", "amount": 2000, "category": "Crédito recibido", "desc": "Crédito de BANCO DEMO (CRED-001)", "ref": "cred:cr1"},
    {"id": "t7", "folio": "MOV-0007", "date": "2026-10-01", "auto": true, "type": "egreso", "amount": 700, "category": "Pago de crédito", "desc": "Pago crédito CRED-001", "ref": "credpay:cp1"}
  ],
  "supMoves": [
    {"id": "sm1", "supplierId": "s1", "type": "compra", "concept": "Guantes", "items": [{"productId": "pr1", "desc": "Guantes", "qty": 10, "cost": 100}],
     "subtotal": 1000, "shipping": 0, "iva": 160.0016, "retIva": 0, "retIsr": 0, "amount": 1160.0016, "credit": false, "date": "2026-08-05", "projectId": "p1"},
    {"id": "sm2", "supplierId": "s2", "type": "compra", "concept": "Jeringas a crédito", "subtotal": 500, "shipping": 50, "iva": 80, "amount": 630, "credit": true, "date": "2026-08-15"}
  ],
  "quotes": [
    {"id": "q1", "folio": "COT-01", "clientId": "c1", "clientName": "DR. PRUEBA", "date": "2026-08-01", "validez": 15, "ivaRate": 0, "status": "convertida",
     "items": [{"desc": "Guantes", "productId": "pr1", "qty": 4, "price": 150}], "saleId": "sale1"},
    {"id": "q3", "folio": "COT-03", "clientId": "", "clientName": "PROSPECTO", "date": "2026-09-05", "validez": 10, "ivaRate": 16, "notes": "Equipo completo", "status": "borrador",
     "items": [{"desc": "Equipo", "productId": "", "qty": 1, "price": 1000}]}
  ],
  "credits": [
    {"id": "cr1", "folio": "CRED-001", "acreedor": "BANCO DEMO", "monto": 2000, "mode": "importe", "tasa": 0, "totalPagar": 2400, "plazo": 4, "fechaInicio": "2026-09-01",
     "pagos": [{"id": "cp1", "date": "2026-10-01", "amount": 700, "interes": 100, "capital": 600}]}
  ],
  "pos": [{"id": "po1"}]
}`

func sample(t *testing.T) *entities.LegacyBackup {
	t.Helper()
	backup, err := Parse([]byte(sampleJSON))
	if err != nil {
		t.Fatalf("el respaldo de ejemplo no se lee: %v", err)
	}

	return backup
}

// build limpia y convierte el respaldo de ejemplo (con los cambios de `mutate`).
func build(t *testing.T, mutate func(*entities.LegacyBackup)) (*entities.Plan, entities.Report, *Log) {
	t.Helper()
	backup := sample(t)
	if mutate != nil {
		mutate(backup)
	}
	log := NewLog()
	plan, report := BuildPlan(Clean(backup, log), log)

	return plan, report, log
}
