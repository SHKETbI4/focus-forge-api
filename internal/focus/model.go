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

type Stats struct {
	TotalSessions           int     `json:"total_sessions"`
	PlannedSessions         int     `json:"planned_sessions"`
	ActiveSessions          int     `json:"active_sessions"`
	CompletedSessions       int     `json:"completed_sessions"`
	FailedSessions          int     `json:"failed_sessions"`
	TotalFocusMinutes       int     `json:"total_focus_minutes"`
	TotalDistractionMinutes int     `json:"total_distraction_minutes"`
	CompletionRate          float64 `json:"completion_rate"`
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
