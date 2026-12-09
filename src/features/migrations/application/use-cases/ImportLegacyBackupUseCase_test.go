package usecases

import (
	"context"
	"errors"
	"os"
	"testing"

	"AlsaMedic-Api/src/features/migrations/application/dtos/request"
	"AlsaMedic-Api/src/features/migrations/domain"
	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

type fakeRepository struct {
	existing bool
	applied  *entities.Plan
	replace  bool
	err      error
}

func (f *fakeRepository) HasBusinessData(context.Context) (bool, error) { return f.existing, nil }

func (f *fakeRepository) Apply(_ context.Context, plan *entities.Plan, replace bool) (bool, error) {
	if f.existing && !replace {
		return false, domain.ErrDataExists
	}
	if f.err != nil {
		return false, f.err
	}
	f.applied, f.replace = plan, replace

	return f.existing, nil
}

const backupJSON = `{
  "meta": {"business": "DEMO"},
  "clients": [{"id": "c1", "folio": "CLI-001", "name": "Cliente"}],
  "sales": [{"id": "s1", "folio": "VTA-0001", "clientId": "c1", "date": "2026-10-01",
             "items": [{"desc": "Algo", "qty": 1, "price": 100}],
             "movs": [{"id": "a1", "type": "abono", "amount": 100, "date": "2026-10-02", "method": "Efectivo"}]}],
  "txns": [{"id": "t1", "folio": "MOV-0001", "date": "2026-10-02", "auto": true, "type": "ingreso", "amount": 100, "category": "Cobro de venta", "ref": "s1|a1"}]
}`

func TestImportGuardsAndModes(t *testing.T) {
	ctx := context.Background()

	t.Run("guarda el plan completo cuando la base está vacía", func(t *testing.T) {
		repo := &fakeRepository{}
		result, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(backupJSON), request.ImportLegacyBackupQuery{})

		if err != nil || !result.Imported || result.Replaced || repo.applied == nil || len(repo.applied.Sales) != 1 || len(repo.applied.Transactions) != 1 {
			t.Fatalf("result=%+v err=%v plan=%+v", result, err, repo.applied)
		}
	})

	t.Run("dry_run no guarda nada", func(t *testing.T) {
		repo := &fakeRepository{existing: true}
		result, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(backupJSON), request.ImportLegacyBackupQuery{DryRun: true})

		if err != nil || !result.DryRun || result.Imported || !result.ExistingData || repo.applied != nil {
			t.Fatalf("result=%+v err=%v", result, err)
		}
	})

	t.Run("sin replace rechaza una base con datos", func(t *testing.T) {
		repo := &fakeRepository{existing: true}
		_, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(backupJSON), request.ImportLegacyBackupQuery{})

		if !errors.Is(err, domain.ErrDataExists) || repo.applied != nil {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("con replace reemplaza", func(t *testing.T) {
		repo := &fakeRepository{existing: true}
		result, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(backupJSON), request.ImportLegacyBackupQuery{Replace: true})

		if err != nil || !result.Replaced || !repo.replace {
			t.Fatalf("result=%+v err=%v", result, err)
		}
	})

	t.Run("un archivo sin datos nunca llega a la base, ni con replace", func(t *testing.T) {
		for _, empty := range []string{`{"clients": [], "sales": []}`, `{"clients": null, "sales": null, "txns": []}`, `{"meta": {}, "sales": []}`} {
			repo := &fakeRepository{existing: true}
			_, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(empty), request.ImportLegacyBackupQuery{Replace: true})

			if !errors.Is(err, domain.ErrInvalidBackup) || repo.applied != nil {
				t.Fatalf("%s: err=%v aplicado=%v", empty, err, repo.applied)
			}
		}
	})

	t.Run("un plazo de crédito desmedido se bloquea sin calcular nada", func(t *testing.T) {
		repo := &fakeRepository{}
		huge := `{"clients": [{"id": "c1", "folio": "CLI-001", "name": "C"}],
		  "credits": [{"id": "x", "folio": "CRED-001", "acreedor": "B", "monto": 100, "plazo": 2000000000, "fechaInicio": "2026-10-01"}]}`
		_, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(huge), request.ImportLegacyBackupQuery{})

		var blocked *domain.BlockedError
		if !errors.As(err, &blocked) || repo.applied != nil {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("rechaza un archivo que no es un respaldo", func(t *testing.T) {
		_, err := NewImportLegacyBackupUseCase(&fakeRepository{}).Execute(ctx, []byte("hola"), request.ImportLegacyBackupQuery{})

		if !errors.Is(err, domain.ErrInvalidBackup) {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("no guarda si el balance cambiaría", func(t *testing.T) {
		repo := &fakeRepository{}
		// El abono desaparece (monto 0) pero su movimiento del libro sigue: el balance dejaría de coincidir.
		broken := `{"clients": [{"id": "c1", "folio": "CLI-001", "name": "C"}], "sales": [{"id": "s1", "folio": "VTA-0001", "clientId": "c1", "date": "2026-10-01"}],
		  "supMoves": [{"id": "x", "supplierId": "falta", "type": "compra", "date": "2026-10-01", "subtotal": 50}]}`
		_, err := NewImportLegacyBackupUseCase(repo).Execute(ctx, []byte(broken), request.ImportLegacyBackupQuery{})

		var blocked *domain.BlockedError
		if !errors.As(err, &blocked) || len(blocked.Issues) == 0 || repo.applied != nil {
			t.Fatalf("err=%v", err)
		}
	})

	t.Run("propaga el error de la base", func(t *testing.T) {
		failure := errors.New("sin conexión")
		_, err := NewImportLegacyBackupUseCase(&fakeRepository{err: failure}).Execute(ctx, []byte(backupJSON), request.ImportLegacyBackupQuery{})

		if !errors.Is(err, failure) {
			t.Fatalf("err=%v", err)
		}
	})
}

// TestRealBackup revisa un respaldo real si se indica LEGACY_BACKUP_FILE; sin esa variable se omite.
func TestRealBackup(t *testing.T) {
	path := os.Getenv("LEGACY_BACKUP_FILE")
	if path == "" {
		t.Skip("LEGACY_BACKUP_FILE no está definida")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	result, err := NewImportLegacyBackupUseCase(&fakeRepository{}).Execute(context.Background(), data, request.ImportLegacyBackupQuery{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range result.Counts {
		t.Logf("%s: %d", count.Label, count.Count)
	}
	for _, warning := range result.Warnings {
		t.Logf("aviso: %s", warning)
	}
}
