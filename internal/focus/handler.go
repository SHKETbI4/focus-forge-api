package focus

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// --- structs --- //
type Handler struct {
	storage *Storage
}

type CreateSessionRequest struct {
	Title           string `json:"title"`
	Goal            string `json:"goal"`
	DurationMinutes int    `json:"duration_minutes"`
}

type FinishSessionRequest struct {
	ResultNote string `json:"result_note"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type CreateDistractionRequest struct {
	Reason  string `json:"reason"`
	Minutes int    `json:"minutes"`
}

// ---------------//

// --- helpers --- //
func writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{
		Error: msg,
	})
}

func handleSessionError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrSessionNotFound) {
		writeError(w, http.StatusNotFound, ErrSessionNotFound.Error())
		return true
	}
	if errors.Is(err, ErrInvalidStatusTransition) {
		writeError(w, http.StatusConflict, ErrInvalidStatusTransition.Error())
		return true
	}
	writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
	return true
}

func handleDistractionError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrEmptyReason) {
		writeError(w, http.StatusBadRequest, ErrEmptyReason.Error())
		return true
	}
	if errors.Is(err, ErrInvalidMinutes) {
		writeError(w, http.StatusBadRequest, ErrInvalidMinutes.Error())
		return true
	}
	if errors.Is(err, ErrSessionNotFound) {
		writeError(w, http.StatusNotFound, ErrSessionNotFound.Error())
		return true
	}
	if errors.Is(err, ErrDistractionNotFound) {
		writeError(w, http.StatusNotFound, ErrDistractionNotFound.Error())
		return true
	}
	writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
	return true
}

// ---------------//

// --- handler ---//
func NewHandler(storage *Storage) *Handler {
	return &Handler{
		storage: storage,
	}
}

func (h *Handler) HandleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		query := r.URL.Query().Get("status")
		if query == "" {
			sessions := h.storage.List()
			writeJSON(w, http.StatusOK, sessions)
			return
		}
		parsedStatus, err := ParseStatus(query)
		if err != nil {
			if errors.Is(err, ErrInvalidStatus) {
				writeError(w, http.StatusBadRequest, ErrInvalidStatus.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
			return
		}
		sessions := h.storage.ListByStatus(parsedStatus)
		writeJSON(w, http.StatusOK, sessions)
		return
	case http.MethodPost:
		var session CreateSessionRequest
		if err := json.NewDecoder(r.Body).Decode(&session); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json body")
			return
		}
		s, err := h.storage.Create(session.Title, session.Goal, session.DurationMinutes)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, s)
	default:
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
	}

}

func (h *Handler) handleSingleSession(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodGet:
		session, err := h.storage.Get(id)
		if handleSessionError(w, err) {
			return
		}
		writeJSON(w, http.StatusOK, session)
		return
	case http.MethodDelete:
		err := h.storage.Delete(id)
		if handleSessionError(w, err) {
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
		return
	}
}

func (h *Handler) handleSessionAction(w http.ResponseWriter, r *http.Request, id int64, actionString string) {
	if r.Method == http.MethodPatch {
		switch actionString {
		case "start":
			session, err := h.storage.StartSession(id)
			if handleSessionError(w, err) {
				return
			}
			writeJSON(w, http.StatusOK, session)
			return
		case "complete":
			var resultNote FinishSessionRequest
			if err := json.NewDecoder(r.Body).Decode(&resultNote); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json body")
				return
			}
			session, err := h.storage.CompleteSession(id, resultNote.ResultNote)
			if handleSessionError(w, err) {
				return
			}
			writeJSON(w, http.StatusOK, session)
			return
		case "fail":
			var resultNote FinishSessionRequest
			if err := json.NewDecoder(r.Body).Decode(&resultNote); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json body")
				return
			}
			session, err := h.storage.FailSession(id, resultNote.ResultNote)
			if handleSessionError(w, err) {
				return
			}
			writeJSON(w, http.StatusOK, session)
			return
		default:
			writeError(w, http.StatusBadRequest, ErrInvalidAction.Error())
			return
		}
	}
	writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
}

func (h *Handler) handleSessionDistractions(w http.ResponseWriter, r *http.Request, sessionID int64) {
	switch r.Method {
	case http.MethodGet:
		distractions, err := h.storage.ListDistractions(sessionID)
		if err != nil {
			if errors.Is(err, ErrSessionNotFound) {
				writeError(w, http.StatusNotFound, ErrSessionNotFound.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
			return
		}
		writeJSON(w, http.StatusOK, distractions)
		return
	case http.MethodPost:
		var distraction CreateDistractionRequest
		if err := json.NewDecoder(r.Body).Decode(&distraction); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json body")
			return
		}
		d, err := h.storage.AddDistraction(sessionID, distraction.Reason, distraction.Minutes)
		if handleDistractionError(w, err) {
			return
		}
		writeJSON(w, http.StatusCreated, d)
		return
	default:
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
		return
	}
}

func (h *Handler) handleSessionDistractionByID(w http.ResponseWriter, r *http.Request, sessionID, distractionID int64) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
		return
	}
	err := h.storage.DeleteDistraction(sessionID, distractionID)
	if handleDistractionError(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleSessionsByID(w http.ResponseWriter, r *http.Request) {
	idAndAction := strings.TrimPrefix(r.URL.Path, "/sessions/")
	if idAndAction == "" {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	parts := strings.Split(idAndAction, "/")
	if len(parts) < 1 || len(parts) > 3 {
		writeError(w, http.StatusBadRequest, ErrInvalidPath.Error())
		return
	}
	idString := parts[0]
	if idString == "" {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	sessionID, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	if sessionID <= 0 {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	if len(parts) == 1 {
		h.handleSingleSession(w, r, sessionID)
		return
	} else if len(parts) == 2 {
		if parts[1] == "" {
			writeError(w, http.StatusBadRequest, ErrInvalidAction.Error())
			return
		}
		if parts[1] == "distractions" {
			h.handleSessionDistractions(w, r, sessionID)
			return
		}
		h.handleSessionAction(w, r, sessionID, parts[1])
		return
	} else {
		if parts[1] != "distractions" {
			writeError(w, http.StatusBadRequest, ErrInvalidPath.Error())
			return
		}
		distractionID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || distractionID < 1 {
			writeError(w, http.StatusBadRequest, ErrInvalidDistractionID.Error())
			return
		}
		h.handleSessionDistractionByID(w, r, sessionID, distractionID)
		return
	}
}

func (h *Handler) HandleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
		return
	}
	stats := h.storage.GetStats()
	writeJSON(w, http.StatusOK, stats)
}
