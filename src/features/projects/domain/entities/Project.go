package entities

import "time"

type Project struct {
	ID         string
	Number     int
	Name       string
	Kind       string
	Status     string
	ClientID   *string
	ClientName *string
	IncomeGoal float64
	StartDate  *time.Time
	TargetDate *time.Time
	Notes      *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
