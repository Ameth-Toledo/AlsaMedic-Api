package request

type CreateProjectRequest struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Status     string   `json:"status"`
	ClientID   *string  `json:"client_id" binding:"omitempty,uuid"`
	IncomeGoal *float64 `json:"income_goal"`
	StartDate  *string  `json:"start_date"`
	TargetDate *string  `json:"target_date"`
	Notes      *string  `json:"notes"`
}
