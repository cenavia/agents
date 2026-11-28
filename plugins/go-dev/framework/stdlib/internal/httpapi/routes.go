package httpapi

import (
	"encoding/json"
	"example.com/taskapi/internal/tasks"
	"net/http"
)

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func New(s *tasks.Store) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("GET /api/v1/tasks", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, s.List()) })
	m.HandleFunc("POST /api/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		title, status, err := readTitle(w, r)
		if err != nil {
			respond(w, status, map[string]string{"error": "invalid request"})
			return
		}
		v, err := s.Create(title)
		if err != nil {
			respond(w, 400, map[string]string{"error": err.Error()})
			return
		}
		respond(w, 201, v)
	})
	return m
}
