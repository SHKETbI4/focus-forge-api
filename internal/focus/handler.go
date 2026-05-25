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

func (h *Handler) HandleSessionsByID(w http.ResponseWriter, r *http.Request) {
	idAndAction := strings.TrimPrefix(r.URL.Path, "/sessions/")
	if idAndAction == "" {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	parts := strings.Split(idAndAction, "/")
	if len(parts) != 1 && len(parts) != 2 {
		writeError(w, http.StatusBadRequest, ErrInvalidPath.Error())
		return
	}
	idString := parts[0]
	if idString == "" {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	id, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	if id <= 0 {
		writeError(w, http.StatusBadRequest, ErrInvalidID.Error())
		return
	}
	if len(parts) == 1 {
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
	} else if len(parts) == 2 {
		if r.Method != http.MethodPatch {
			writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
			return
		}
		actionString := parts[1]
		if actionString == "" {
			writeError(w, http.StatusBadRequest, ErrInvalidAction.Error())
			return
		}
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
		}
	}
}
