package legacy

import (
	"encoding/json"

	"AlsaMedic-Api/src/features/migrations/domain"
	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

// Parse lee el .json del sistema anterior. Las listas que falten quedan vacías.
func Parse(data []byte) (*entities.LegacyBackup, error) {
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(data, &shape); err != nil {
		return nil, &domain.InvalidBackupError{Reason: "no es un JSON válido"}
	}
	if shape["sales"] == nil && shape["clients"] == nil {
		return nil, &domain.InvalidBackupError{Reason: "faltan las listas de clientes y ventas"}
	}

	var backup entities.LegacyBackup
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, &domain.InvalidBackupError{Reason: "el contenido no tiene el formato del respaldo (revisa que los números sean números y los textos, textos)"}
	}

	return &backup, nil
}
