package focus

import (
	"sort"
	"strings"
	"sync"
	"time"
)

type Storage struct {
	sessions          map[int64]FocusSession
	nextSessionID     int64
	distractions      map[int64]Distraction
	nextDistractionID int64
	mtx               sync.RWMutex
}

func NewStorage() *Storage {
	return &Storage{
		sessions:          make(map[int64]FocusSession),
		distractions:      make(map[int64]Distraction),
		nextSessionID:     1,
		nextDistractionID: 1,
	}
}

func (s *Storage) Create(title, goal string, durationMinutes int) (FocusSession, error) {
	title = strings.TrimSpace(title)
	goal = strings.TrimSpace(goal)

	if title == "" {
		return FocusSession{}, ErrEmptyTitle
	}
	if goal == "" {
		return FocusSession{}, ErrEmptyGoal
	}
	if durationMinutes <= 0 {
		return FocusSession{}, ErrInvalidDuration
	}

	s.mtx.Lock()
	defer s.mtx.Unlock()

	newSession := FocusSession{
		ID:              s.nextSessionID,
		Title:           title,
		Goal:            goal,
		DurationMinutes: durationMinutes,
		Status:          StatusPlanned,
		CreatedAt:       time.Now(),
	}
	s.sessions[s.nextSessionID] = newSession
	s.nextSessionID++

	return newSession, nil
}

func (s *Storage) List() []FocusSession {
	s.mtx.RLock()

	list := make([]FocusSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		list = append(list, session)
	}

	s.mtx.RUnlock()

	sort.Slice(list, func(i int, j int) bool { return list[i].ID < list[j].ID })

	return list
}

func (s *Storage) ListByStatus(status Status) []FocusSession {
	s.mtx.RLock()

	list := make([]FocusSession, 0, len(s.sessions))
	for _, session := range s.sessions {
		if session.Status == status {
			list = append(list, session)
		}
	}

	s.mtx.RUnlock()
	sort.Slice(list, func(i int, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (s *Storage) Get(id int64) (FocusSession, error) {
	s.mtx.RLock()
	defer s.mtx.RUnlock()

	val, ok := s.sessions[id]
	if !ok {
		return FocusSession{}, ErrSessionNotFound
	}
	return val, nil
}

func (s *Storage) Delete(id int64) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	_, ok := s.sessions[id]
	if !ok {
		return ErrSessionNotFound
	}

	for _, distraction := range s.distractions {
		if distraction.SessionID == id {
			delete(s.distractions, distraction.ID)
		}
	}

	delete(s.sessions, id)

	return nil
}

func (s *Storage) StartSession(id int64) (FocusSession, error) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	session, ok := s.sessions[id]
	if !ok {
		return FocusSession{}, ErrSessionNotFound
	}

	if session.Status != StatusPlanned {
		return FocusSession{}, ErrInvalidStatusTransition
	}

	now := time.Now()
	session.StartedAt = &now
	session.Status = StatusActive

	s.sessions[id] = session

	return session, nil
}

func (s *Storage) CompleteSession(id int64, resultNote string) (FocusSession, error) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	session, ok := s.sessions[id]
	if !ok {
		return FocusSession{}, ErrSessionNotFound
	}

	if session.Status != StatusActive {
		return FocusSession{}, ErrInvalidStatusTransition
	}

	session.ResultNote = strings.TrimSpace(resultNote)
	now := time.Now()
	session.FinishedAt = &now
	session.Status = StatusCompleted

	s.sessions[id] = session

	return session, nil
}

func (s *Storage) FailSession(id int64, resultNote string) (FocusSession, error) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	session, ok := s.sessions[id]
	if !ok {
		return FocusSession{}, ErrSessionNotFound
	}

	if session.Status != StatusActive {
		return FocusSession{}, ErrInvalidStatusTransition
	}

	session.ResultNote = strings.TrimSpace(resultNote)
	now := time.Now()
	session.FinishedAt = &now
	session.Status = StatusFailed

	s.sessions[id] = session

	return session, nil
}

func (s *Storage) AddDistraction(sessionID int64, reason string, minutes int) (Distraction, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Distraction{}, ErrEmptyReason
	}
	if minutes <= 0 {
		return Distraction{}, ErrInvalidMinutes
	}

	s.mtx.Lock()
	defer s.mtx.Unlock()

	_, ok := s.sessions[sessionID]
	if !ok {
		return Distraction{}, ErrSessionNotFound
	}

	distraction := Distraction{
		ID:        s.nextDistractionID,
		Reason:    reason,
		Minutes:   minutes,
		SessionID: sessionID,
		CreatedAt: time.Now(),
	}

	s.distractions[s.nextDistractionID] = distraction
	s.nextDistractionID++

	return distraction, nil
}

func (s *Storage) ListDistractions(sessionID int64) ([]Distraction, error) {
	s.mtx.RLock()

	_, ok := s.sessions[sessionID]
	if !ok {
		s.mtx.RUnlock()
		return []Distraction{}, ErrSessionNotFound
	}

	distractionsList := make([]Distraction, 0, len(s.distractions))

	for _, distr := range s.distractions {
		if distr.SessionID == sessionID {
			distractionsList = append(distractionsList, distr)
		}
	}

	s.mtx.RUnlock()

	sort.Slice(distractionsList, func(i int, j int) bool { return distractionsList[i].ID < distractionsList[j].ID })

	return distractionsList, nil
}

func (s *Storage) DeleteDistraction(sessionID, distractionID int64) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	_, ok := s.sessions[sessionID]
	if !ok {
		return ErrSessionNotFound
	}
	tmp, ok := s.distractions[distractionID]
	if !ok {
		return ErrDistractionNotFound
	}
	if tmp.SessionID != sessionID {
		return ErrDistractionNotFound
	}

	delete(s.distractions, distractionID)

	return nil
}

func (s *Storage) GetStats() Stats {
	s.mtx.RLock()
	defer s.mtx.RUnlock()

	if len(s.sessions) == 0 {
		return Stats{}
	}

	stats := Stats{
		TotalSessions: len(s.sessions),
	}

	for _, session := range s.sessions {
		switch session.Status {
		case StatusPlanned:
			stats.PlannedSessions++
		case StatusActive:
			stats.ActiveSessions++
		case StatusCompleted:
			stats.CompletedSessions++
		case StatusFailed:
			stats.FailedSessions++
		}
		stats.TotalFocusMinutes += session.DurationMinutes
	}

	for _, distraction := range s.distractions {
		stats.TotalDistractionMinutes += distraction.Minutes
	}

	stats.CompletionRate = float64(stats.CompletedSessions) / float64(stats.TotalSessions) * 100

	return stats
}
