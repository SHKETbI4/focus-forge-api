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
	idString := strings.TrimPrefix(r.URL.Path, "/sessions/")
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
	switch r.Method {
	case http.MethodGet:
		session, err := h.storage.Get(id)
		if errors.Is(err, ErrSessionNotFound) {
			writeError(w, http.StatusNotFound, ErrSessionNotFound.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
			return
		}
		writeJSON(w, http.StatusOK, session)
	case http.MethodDelete:
		err := h.storage.Delete(id)
		if errors.Is(err, ErrSessionNotFound) {
			writeError(w, http.StatusNotFound, ErrSessionNotFound.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, ErrInternalServer.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
	}
}
