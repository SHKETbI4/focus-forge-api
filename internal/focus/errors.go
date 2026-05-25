package focus

import "errors"

var (
	ErrEmptyTitle = errors.New("empty title")

	ErrEmptyGoal = errors.New("empty goal")

	ErrInvalidDuration = errors.New("duration must be positive")

	ErrSessionNotFound = errors.New("session not found")

	ErrMethodNotAllowed = errors.New("methond not allowed")

	ErrInvalidID = errors.New("invalid session id")

	ErrInternalServer = errors.New("internal server error")

	ErrInvalidStatus = errors.New("invalid status")

	ErrInvalidStatusTransition = errors.New("invalid status transition")

	ErrInvalidPath = errors.New("invalid path")

	ErrInvalidAction = errors.New("invalid action")
)
