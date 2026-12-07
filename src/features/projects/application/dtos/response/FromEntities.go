package response

import "AlsaMedic-Api/src/features/projects/domain/entities"

func FromEntities(projects []entities.Project) []ProjectResponse {
	results := make([]ProjectResponse, 0, len(projects))
	for i := range projects {
		results = append(results, FromEntity(&projects[i]))
	}
	return results
}
