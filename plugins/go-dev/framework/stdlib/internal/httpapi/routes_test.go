package httpapi

import (
	"example.com/taskapi/internal/tasks"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	h := New(tasks.New())
	for _, tc := range []struct {
		method, path, body, content string
		want                        int
	}{{"GET", "/healthz", "", "", 200}, {"GET", "/api/v1/tasks", "", "", 200}, {"POST", "/api/v1/tasks", `{"title":"test"}`, "application/json", 201}, {"POST", "/api/v1/tasks", `{"title":""}`, "application/json", 400}, {"POST", "/api/v1/tasks", `{"title":"a","extra":true}`, "application/json", 400}, {"POST", "/api/v1/tasks", `{"title":"a"} {}`, "application/json", 400}, {"POST", "/api/v1/tasks", `{"title":"a"}`, "text/plain", 415}, {"POST", "/api/v1/tasks", `{"title":"` + strings.Repeat("a", 5000) + `"}`, "application/json", 413}} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.content)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}
