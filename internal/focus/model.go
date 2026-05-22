package focus

import "time"

type Status string

const (
	StatusPlanned   Status = "planned"
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type FocusSession struct {
	ID              int64
	Title           string
	Goal            string
	DurationMinutes int
	Status          Status
	CreatedAt       time.Time
	StartedAt       *time.Time
	FinishedAt      *time.Time
	ResultNote      string
}
