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
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Goal            string     `json:"goal"`
	DurationMinutes int        `json:"duration_minutes"`
	Status          Status     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	StartedAt       *time.Time `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	ResultNote      string     `json:"result_note"`
}

type Distraction struct {
	ID        int64     `json:"id"`
	Reason    string    `json:"reason"`
	SessionID int64     `json:"session_id"`
	Minutes   int       `json:"minutes"`
	CreatedAt time.Time `json:"created_at"`
}

func ParseStatus(s string) (Status, error) {
	switch Status(s) {
	case StatusPlanned:
		return StatusPlanned, nil
	case StatusFailed:
		return StatusFailed, nil
	case StatusCompleted:
		return StatusCompleted, nil
	case StatusActive:
		return StatusActive, nil
	}
	return "", ErrInvalidStatus
}
