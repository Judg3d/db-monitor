package web

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"db-monitor/internal/checks"
	"db-monitor/internal/config"
	"db-monitor/internal/history"
)

func TestStatusHandlerReturnsExpectedShape(t *testing.T) {
	resetState(t)
	stateMu.Lock()
	state.Results = []checks.Result{{Name: "Garage S3", Status: "HEALTHY", Details: []string{"ok"}, CheckedHost: "garage-1", DurationMS: 12}}
	updated := "12:34:56"
	state.LastUpdated = &updated
	state.BucketHistory = map[string][]history.Bucket{"Garage S3": {{Key: "2026-06-19 00:00", Status: "HEALTHY"}}}
	state.CurrentBuckets = map[string]history.CurrentBucket{"Garage S3": {Key: "2026-06-19 06:00", Counts: map[string]int{"HEALTHY": 1}}}
	stateMu.Unlock()

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	statusHandler(60, "https://db-monitor.example.com").ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status code = %d, want 200", rr.Code)
	}
	if got := rr.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if body["refresh_interval"].(float64) != 60 {
		t.Fatalf("refresh_interval = %v, want 60", body["refresh_interval"])
	}
	if body["results"] == nil || body["history"] == nil || body["last_updated"] == nil {
		t.Fatalf("missing expected keys: %#v", body)
	}
	if body["external_url"] != "https://db-monitor.example.com" {
		t.Fatalf("external_url = %v", body["external_url"])
	}
}

func TestMuxRoutesStatusAndHealth(t *testing.T) {
	resetState(t)
	tmpl := template.Must(template.New("index.html").Parse("ok"))
	h := newMux(tmpl, config.Config{RefreshInterval: 60})

	for _, tc := range []struct {
		path string
		want int
	}{{"/api/status", http.StatusOK}, {"/healthz", http.StatusOK}, {"/status", http.StatusNotFound}} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rr.Code != tc.want {
			t.Fatalf("%s code = %d, want %d", tc.path, rr.Code, tc.want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	tmpl := template.Must(template.New("index.html").Parse("ok"))
	h := newMux(tmpl, config.Config{RefreshInterval: 60})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	for _, name := range []string{"X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options", "Content-Security-Policy", "Cache-Control"} {
		if strings.TrimSpace(rr.Header().Get(name)) == "" {
			t.Fatalf("missing header %s", name)
		}
	}
}

func resetState(t *testing.T) {
	t.Helper()
	setEmptyState := func() {
		stateMu.Lock()
		defer stateMu.Unlock()
		state = appState{Results: []checks.Result{}, BucketHistory: map[string][]history.Bucket{}, CurrentBuckets: map[string]history.CurrentBucket{}}
	}
	setEmptyState()
	t.Cleanup(setEmptyState)
}
