package response

import "time"

type ProjectResponse struct {
	ID         string    `json:"id"`
	Number     int       `json:"number"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	Status     string    `json:"status"`
	ClientID   *string   `json:"client_id,omitempty"`
	Client     *string   `json:"client,omitempty"`
	IncomeGoal float64   `json:"income_goal"`
	StartDate  *string   `json:"start_date,omitempty"`
	TargetDate *string   `json:"target_date,omitempty"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
