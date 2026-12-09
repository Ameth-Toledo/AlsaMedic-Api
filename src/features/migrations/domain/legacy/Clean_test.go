package legacy

import (
	"strings"
	"testing"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

func cleaned(t *testing.T, mutate func(*entities.LegacyBackup)) (*entities.LegacyBackup, *Log) {
	t.Helper()
	backup := sample(t)
	if mutate != nil {
		mutate(backup)
	}
	log := NewLog()

	return Clean(backup, log), log
}

func TestCleanTidiesTextAndContacts(t *testing.T) {
	backup, log := cleaned(t, func(b *entities.LegacyBackup) {
		b.Clients[0].Name = "  DR.   PRUEBA "
		b.Clients[0].Notes = "Línea 1  \n   Línea 2"
		b.Clients[0].Email = " Ventas@Demo.COM "
		b.Clients[0].RFC = "abc 010101-ab1"
		b.Clients[1].Email = "no-es-correo"
		b.Clients[1].RFC = "ABCDEFGHIJKLMNOP"
	})

	if client := backup.Clients[0]; client.Name != "DR. PRUEBA" || client.Notes != "Línea 1\nLínea 2" || client.Email != "ventas@demo.com" || client.RFC != "ABC010101AB1" {
		t.Errorf("cliente mal limpiado: %+v", client)
	}
	if client := backup.Clients[1]; client.Email != "" || client.RFC != "" {
		t.Errorf("correo y RFC inválidos deben omitirse: %+v", client)
	}
	if warnings := strings.Join(log.Warnings(), "\n"); !strings.Contains(warnings, "no es válido") || !strings.Contains(warnings, "más de 13 caracteres") {
		t.Errorf("debe avisar: %v", log.Warnings())
	}
}

func TestCleanDropsNoiseAndDanglingRefs(t *testing.T) {
	backup, log := cleaned(t, func(b *entities.LegacyBackup) {
		b.Sales[0].Movs = append(b.Sales[0].Movs, entities.LegacySaleMovement{ID: "a9", Type: "abono", Amount: 0.001, Date: "2026-08-30"})
		b.Sales[1].Items = append(b.Sales[1].Items, entities.LegacySaleItem{Desc: "Mal", Qty: 0.0001, Price: 10})
		b.Sales[0].Items[0].ProductID = "fantasma"
		b.Quotes[0].SaleID = "fantasma"
		b.Txns[0].Ref = "fantasma|a1"
		b.Stock = append(b.Stock, entities.LegacyStockMove{ID: "m9", ProductID: "no-existe", Type: "entrada", Qty: 1, Date: "2026-08-30"})
	})

	if len(backup.Sales[0].Movs) != 2 || len(backup.Sales[1].Items) != 2 || len(backup.Stock) != 3 {
		t.Errorf("deben quitarse los importes en 0: %d abonos, %d renglones, %d movimientos", len(backup.Sales[0].Movs), len(backup.Sales[1].Items), len(backup.Stock))
	}
	if backup.Sales[0].Items[0].ProductID != "" || backup.Quotes[0].SaleID != "" || backup.Txns[0].Ref != "" {
		t.Error("las referencias a registros que no existen deben quitarse")
	}
	if len(log.Blockers()) != 0 {
		t.Errorf("el ruido no debe bloquear: %v", log.Blockers())
	}
}

func TestCleanBlocksWhatWouldChangeWhatIsOwed(t *testing.T) {
	cases := map[string]func(*entities.LegacyBackup){
		"movimiento que no es abono": func(b *entities.LegacyBackup) {
			b.Sales[0].Movs = append(b.Sales[0].Movs, entities.LegacySaleMovement{ID: "n1", Type: "nota", Amount: 50, Date: "2026-08-30"})
		},
		"abono negativo":        func(b *entities.LegacyBackup) { b.Sales[0].Movs[0].Amount = -5 },
		"abono con fecha mala":  func(b *entities.LegacyBackup) { b.Sales[0].Movs[0].Date = "2026-02-31" },
		"precio negativo":       func(b *entities.LegacyBackup) { b.Sales[1].Items[0].Price = -10 },
		"compra con importe <0": func(b *entities.LegacyBackup) { b.SupMoves[1].Shipping = -1 },
		"plazo desmedido":       func(b *entities.LegacyBackup) { b.Credits[0].Term = 2000000000 },
		"tasa fuera de rango":   func(b *entities.LegacyBackup) { b.Credits[0].Rate = 5000 },
		"pago de crédito malo":  func(b *entities.LegacyBackup) { b.Credits[0].Payments[0].Amount = -1 },
		"venta sin folio":       func(b *entities.LegacyBackup) { b.Sales[0].Folio = "  " },
		"cotización sin folio":  func(b *entities.LegacyBackup) { b.Quotes[0].Folio = "" },
	}

	for name, mutate := range cases {
		if _, log := cleaned(t, mutate); len(log.Blockers()) == 0 {
			t.Errorf("%s: debe bloquear la migración", name)
		}
	}
}

func TestCleanTrimsIdsAndRejectsOutOfRangeValues(t *testing.T) {
	backup, log := cleaned(t, func(b *entities.LegacyBackup) {
		b.Products[0].ID = " pr1 "
		b.Stock[0].ProductID = "pr1 "
		b.Sales[0].Items[0].Price = 1e12
	})

	if backup.Products[0].ID != "pr1" || len(backup.Stock) != 3 {
		t.Errorf("los ids con espacios deben recortarse: %q, %d movimientos", backup.Products[0].ID, len(backup.Stock))
	}
	if len(log.Blockers()) == 0 {
		t.Error("un importe que no cabe en la base debe bloquear")
	}
	if _, ok := ParseDate("0001-01-01"); ok {
		t.Error("un año fuera de 1900-2100 no es una fecha válida")
	}
	if _, ok := FolioNumber("VTA-99999999999"); ok {
		t.Error("un folio con demasiados dígitos no debe aceptarse")
	}
}

func TestCleanKeepsUniqueKeys(t *testing.T) {
	backup, log := cleaned(t, func(b *entities.LegacyBackup) {
		b.Clients = append(b.Clients, entities.LegacyClient{ID: "c9", Folio: "CLI-001", Name: "Repetido"})
		b.Suppliers = append(b.Suppliers, entities.LegacySupplier{ID: "s1", Folio: "PRV-009", Name: "Mismo id"})
		b.Products = append(b.Products, entities.LegacyProduct{ID: "pr7", Folio: "PRD-007", Name: "Con SKU repetido", SKU: "j-5"})
		b.Projects = append(b.Projects, entities.LegacyProject{ID: "p2", Folio: "PRY-002", Name: " insumos "})
		b.Txns = append(b.Txns, b.Txns[4])
	})

	if len(backup.Clients) != 2 || len(backup.Suppliers) != 2 || len(backup.Projects) != 1 {
		t.Errorf("los repetidos deben omitirse: %d clientes, %d proveedores, %d proyectos", len(backup.Clients), len(backup.Suppliers), len(backup.Projects))
	}
	if backup.Products[len(backup.Products)-1].SKU != "" {
		t.Error("el SKU repetido debe quitarse")
	}
	if len(log.Blockers()) == 0 {
		t.Error("omitir un movimiento del libro repetido debe bloquear: cambiaría el balance")
	}
}

func TestCleanComputesCreditTotalAndMeta(t *testing.T) {
	backup, _ := cleaned(t, func(b *entities.LegacyBackup) {
		b.Credits = append(b.Credits, entities.LegacyCredit{ID: "cr2", Folio: "CRED-002", Creditor: "OTRO", Amount: 1800.47, Mode: "tasa", Term: 1, StartDate: "2026-10-31"})
		b.Meta.Currency = "mxn"
		b.Meta.Theme = "azul"
		b.Meta.IncomeCats = []string{" Ventas ", "", "ventas", "Otros ingresos"}
	})

	if credit := backup.Credits[1]; credit.TotalToPay != 1800.47 || credit.Term != 1 {
		t.Errorf("el total a pagar en 0 debe calcularse: %+v", credit)
	}
	if backup.Meta.Currency != "MXN" || backup.Meta.Theme != "" || len(backup.Meta.IncomeCats) != 2 {
		t.Errorf("meta mal limpiada: %+v", backup.Meta)
	}
}

func TestParseRejectsWhatIsNotABackup(t *testing.T) {
	for name, input := range map[string]string{"texto": "hola", "arreglo": "[]", "otro objeto": `{"foo": 1}`, "tipos mal": `{"clients": [{"id": 5}]}`} {
		if _, err := Parse([]byte(input)); err == nil {
			t.Errorf("%s debe rechazarse", name)
		}
	}
	if backup, err := Parse([]byte(`{"clients": [], "sales": []}`)); err != nil || backup.Txns != nil {
		t.Errorf("las listas que faltan quedan vacías: %v %v", backup, err)
	}
}

func TestTidyAndEmailHelpers(t *testing.T) {
	log := NewLog()
	if text := Tidy("  a   b c ", log); text == nil || *text != "a b c" {
		t.Errorf("Tidy = %v", text)
	}
	if Tidy("   ", log) != nil || Tidy("", log) != nil {
		t.Error("vacío debe ser nil")
	}
	if Fold("  ÁÉÍÓÚÑ ") != "aeioun" {
		t.Errorf("Fold = %q", Fold("  ÁÉÍÓÚÑ "))
	}
	if n, ok := FolioNumber("PRD-004"); !ok || n != 4 {
		t.Errorf("FolioNumber = %d %v", n, ok)
	}
	if PositiveQuantity(0.0004) || !PositiveQuantity(0.001) || PositiveMoney(0.004) || !PositiveMoney(0.01) {
		t.Error("los importes se validan ya redondeados")
	}
}
