package domain

import (
	"context"

	"AlsaMedic-Api/src/features/settings/domain/entities"
)

type ISettingsRepository interface {
	// Get devuelve la configuración; si aún no existe, la de fábrica.
	Get(ctx context.Context) (*entities.Settings, error)
	// Save reemplaza la configuración y sincroniza las categorías manuales en una transacción.
	Save(ctx context.Context, settings *entities.Settings) error
}
