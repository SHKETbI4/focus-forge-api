package focus

import "errors"

var (
	ErrEmptyTitle = errors.New("empty title")

	ErrEmptyGoal = errors.New("empty goal")

	ErrInvalidDuration = errors.New("duration must be positive")

	ErrSessionNotFound = errors.New("session not found")
)
