package focus

import "time"

const (
	StatusPlanned   string = "planned"
	StatusActive    string = "active"
	StatusCompleted string = "compeleted"
	StatusFailed    string = "failed"
)

type FocusSession struct {
	ID              int64
	Title           string
	Goal            string
	DurationMinutes int
	Status          string
	CreatedAt       time.Time
	StartedAt       *time.Time
	FinishedAt      *time.Time
	ResultNote      string
}
