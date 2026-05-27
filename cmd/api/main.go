package main

import (
	"fmt"
	"focus-forge-api/internal/focus"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}

func main() {
	s := focus.NewStorage()
	h := focus.NewHandler(s)

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/sessions", h.HandleSessions)
	http.HandleFunc("/sessions/", h.HandleSessionsByID)
	http.HandleFunc("/stats", h.HandleStats)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
