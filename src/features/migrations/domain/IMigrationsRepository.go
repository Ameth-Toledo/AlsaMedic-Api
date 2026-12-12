package domain

import (
	"context"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

type IMigrationsRepository interface {
	// HasBusinessData indica si ya hay clientes, ventas, productos u otros datos del negocio.
	HasBusinessData(ctx context.Context) (bool, error)
	// Apply guarda el plan completo en una sola transacción. Dentro de ella (con un candado, para que
	// dos migraciones no se mezclen) revisa si ya hay datos: sin replace devuelve ErrDataExists; con
	// replace los borra antes. Devuelve si reemplazó datos. Si algo falla no queda nada a medias.
	Apply(ctx context.Context, plan *entities.Plan, replace bool) (replaced bool, err error)
}
