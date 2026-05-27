package focus

import "errors"

var (
	ErrEmptyTitle = errors.New("empty title")

	ErrEmptyGoal = errors.New("empty goal")

	ErrEmptyReason = errors.New("empty reason")

	ErrInvalidDuration = errors.New("duration must be positive")

	ErrInvalidMinutes = errors.New("minutes must be positive")

	ErrDistractionNotFound = errors.New("distraction not found")

	ErrSessionNotFound = errors.New("session not found")

	ErrMethodNotAllowed = errors.New("method not allowed")

	ErrInvalidID = errors.New("invalid session id")

	ErrInvalidDistractionID = errors.New("invalid distraction id")

	ErrInvalidStatus = errors.New("invalid status")

	ErrInvalidStatusTransition = errors.New("invalid status transition")

	ErrInvalidPath = errors.New("invalid path")

	ErrInvalidAction = errors.New("invalid action")

	ErrInternalServer = errors.New("internal server error")
)
