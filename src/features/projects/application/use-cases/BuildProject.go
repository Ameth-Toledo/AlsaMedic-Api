package usecases

import (
	"math"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/projects/domain/entities"
)

const (
	dateLayout    = "2006-01-02"
	defaultStatus = "Activo"
)

var (
	validKinds    = map[string]bool{"Productos": true, "Servicios": true}
	validStatuses = map[string]bool{"Activo": true, "Pausado": true, "Completado": true, "Cancelado": true}
)

// projectFields son los datos editables de un proyecto, iguales al crear y al actualizar.
type projectFields struct {
	Name       string
	Kind       string
	Status     string
	ClientID   *string
	IncomeGoal *float64
	StartDate  *string
	TargetDate *string
	Notes      *string
}

// buildProject aplica las reglas de negocio de un proyecto: nombre, clasificación
// y estado válidos (Activo por defecto), meta no negativa y fechas coherentes.
func buildProject(fields projectFields) (*entities.Project, error) {
	name := strings.TrimSpace(fields.Name)
	if name == "" {
		return nil, ErrNameRequired
	}

	if !validKinds[fields.Kind] {
		return nil, ErrInvalidKind
	}

	status := fields.Status
	if status == "" {
		status = defaultStatus
	}
	if !validStatuses[status] {
		return nil, ErrInvalidStatus
	}

	goal := 0.0
	if fields.IncomeGoal != nil {
		goal = *fields.IncomeGoal
	}
	if math.IsNaN(goal) || math.IsInf(goal, 0) || goal < 0 {
		return nil, ErrInvalidIncomeGoal
	}

	startDate, err := parseDate(fields.StartDate)
	if err != nil {
		return nil, err
	}
	targetDate, err := parseDate(fields.TargetDate)
	if err != nil {
		return nil, err
	}
	if startDate != nil && targetDate != nil && targetDate.Before(*startDate) {
		return nil, ErrTargetBeforeStart
	}

	return &entities.Project{
		Name:       name,
		Kind:       fields.Kind,
		Status:     status,
		ClientID:   cleanOptional(fields.ClientID),
		IncomeGoal: math.Round(goal*100) / 100,
		StartDate:  startDate,
		TargetDate: targetDate,
		Notes:      cleanOptional(fields.Notes),
	}, nil
}

func parseDate(value *string) (*time.Time, error) {
	cleaned := cleanOptional(value)
	if cleaned == nil {
		return nil, nil
	}

	parsed, err := time.Parse(dateLayout, *cleaned)
	if err != nil {
		return nil, ErrInvalidDate
	}

	return &parsed, nil
}

func cleanOptional(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
