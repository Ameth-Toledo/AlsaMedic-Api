package usecases

import (
	"context"
	"time"

	"AlsaMedic-Api/src/features/migrations/application/dtos/request"
	"AlsaMedic-Api/src/features/migrations/application/dtos/response"
	"AlsaMedic-Api/src/features/migrations/domain"
	"AlsaMedic-Api/src/features/migrations/domain/entities"
	"AlsaMedic-Api/src/features/migrations/domain/legacy"
)

// importTimeout acota la migración: mientras corre, la base mantiene un candado sobre las tablas del negocio.
const importTimeout = 2 * time.Minute

type ImportLegacyBackupUseCase struct {
	repo domain.IMigrationsRepository
}

func NewImportLegacyBackupUseCase(repo domain.IMigrationsRepository) *ImportLegacyBackupUseCase {
	return &ImportLegacyBackupUseCase{repo: repo}
}

// Execute lee el respaldo, lo limpia y lo separa en las tablas de la base. Con dry_run solo informa;
// si ya hay datos del negocio exige replace. Todo se guarda en una transacción o nada.
func (uc *ImportLegacyBackupUseCase) Execute(ctx context.Context, data []byte, options request.ImportLegacyBackupQuery) (*response.MigrationResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, importTimeout)
	defer cancel()

	backup, err := legacy.Parse(data)
	if err != nil {
		return nil, err
	}

	log := legacy.NewLog()
	plan, report := legacy.BuildPlan(legacy.Clean(backup, log), log)
	if blockers := log.Blockers(); len(blockers) > 0 {
		return nil, &domain.BlockedError{Issues: blockers}
	}
	// Un archivo sin datos no debe llegar a la base: con replace borraría todo el negocio.
	if isEmpty(plan) {
		return nil, &domain.InvalidBackupError{Reason: "el respaldo no trae datos para migrar"}
	}

	result := response.FromReport(report)
	if options.DryRun {
		existing, err := uc.repo.HasBusinessData(ctx)
		if err != nil {
			return nil, err
		}
		result.DryRun, result.ExistingData = true, existing

		return &result, nil
	}

	replaced, err := uc.repo.Apply(ctx, plan, options.Replace)
	if err != nil {
		return nil, err
	}
	result.Imported, result.ExistingData, result.Replaced = true, replaced, replaced

	return &result, nil
}

func isEmpty(plan *entities.Plan) bool {
	return len(plan.Clients)+len(plan.Suppliers)+len(plan.Projects)+len(plan.Products)+len(plan.Quotations)+
		len(plan.Sales)+len(plan.Purchases)+len(plan.Credits)+len(plan.Transactions)+len(plan.InventoryMovements) == 0
}
