package response

import (
	"time"

	"AlsaMedic-Api/src/features/projects/domain/entities"
)

const dateLayout = "2006-01-02"

func FromEntity(project *entities.Project) ProjectResponse {
	return ProjectResponse{
		ID:         project.ID,
		Number:     project.Number,
		Name:       project.Name,
		Kind:       project.Kind,
		Status:     project.Status,
		ClientID:   project.ClientID,
		Client:     project.ClientName,
		IncomeGoal: project.IncomeGoal,
		StartDate:  formatDate(project.StartDate),
		TargetDate: formatDate(project.TargetDate),
		Notes:      project.Notes,
		CreatedAt:  project.CreatedAt,
		UpdatedAt:  project.UpdatedAt,
	}
}

func formatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.Format(dateLayout)
	return &formatted
}
