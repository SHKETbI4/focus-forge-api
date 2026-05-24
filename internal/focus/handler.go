package focus

import (
	"encoding/json"
	"net/http"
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
		sessions := h.storage.List()
		writeJSON(w, http.StatusOK, sessions)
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
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}

}
