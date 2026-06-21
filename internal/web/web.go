package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"db-monitor/internal/checks"
	"db-monitor/internal/config"
	"db-monitor/internal/history"
	"db-monitor/internal/notifier"
)

type processor interface{ ProcessResults([]checks.Result) }

type appState struct {
	Results        []checks.Result                  `json:"results"`
	LastUpdated    *string                          `json:"last_updated"`
	BucketHistory  map[string][]history.Bucket      `json:"bucket_history"`
	CurrentBuckets map[string]history.CurrentBucket `json:"current_buckets"`
}

var (
	state   = appState{Results: []checks.Result{}, BucketHistory: map[string][]history.Bucket{}, CurrentBuckets: map[string]history.CurrentBucket{}}
	stateMu sync.Mutex
)

func Run(ctx context.Context, cfg config.Config, configDir string) error {
	historyPath := filepath.Join(configDir, "history.json")
	stateMu.Lock()
	state.BucketHistory = history.Load(historyPath)
	loaded := 0
	for _, buckets := range state.BucketHistory {
		loaded += len(buckets)
	}
	if loaded > 0 {
		log.Printf("Loaded %d historical buckets from disk", loaded)
	}
	stateMu.Unlock()

	var alerts processor
	if cfg.Notifications != nil {
		n, err := notifier.New(*cfg.Notifications)
		if err != nil {
			log.Printf("Failed to initialise notifier: %v", err)
		} else {
			alerts = n
			log.Printf("Telegram notifications enabled")
		}
	}

	go checkerLoop(ctx, cfg, alerts, historyPath)

	log.Printf("Waiting for initial checks to complete...")
	for {
		stateMu.Lock()
		ready := len(state.Results) > 0
		stateMu.Unlock()
		if ready {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}

	tmpl, err := template.ParseFiles(filepath.Join(configDir, "templates", "index.html"))
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}
	server := &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.WebHost, cfg.WebPort), Handler: newMux(tmpl, cfg)}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("db-monitor ready on http://%s", server.Addr)
		if cfg.ExternalURL != "" {
			log.Printf("external dashboard URL: %s", cfg.ExternalURL)
		}
		errCh <- server.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func newMux(tmpl *template.Template, cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if err := tmpl.Execute(w, nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("/api/status", statusHandler(cfg.RefreshInterval, cfg.ExternalURL))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		if r.URL.Path == "/api/status" {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func checkerLoop(ctx context.Context, cfg config.Config, alerts processor, historyPath string) {
	interval := time.Duration(cfg.RefreshInterval) * time.Second
	for {
		log.Printf("Running cluster checks...")
		results := checks.Run(cfg)
		stateMu.Lock()
		nowStr := time.Now().Format("15:04:05")
		state.Results = results
		state.LastUpdated = &nowStr
		if history.RecordCheck(results, state.BucketHistory, state.CurrentBuckets, time.Now()) {
			history.Save(historyPath, state.BucketHistory)
		}
		stateMu.Unlock()
		if alerts != nil {
			alerts.ProcessResults(results)
		}
		log.Printf("Checks complete. Next run in %ds", cfg.RefreshInterval)
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func statusHandler(refreshInterval int, externalURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stateMu.Lock()
		h := map[string][]history.Bucket{}
		for name, buckets := range state.BucketHistory {
			copyBuckets := append([]history.Bucket{}, buckets...)
			cb := state.CurrentBuckets[name]
			copyBuckets = append(copyBuckets, history.Bucket{Key: "now", Status: history.MajorityStatus(cb.Counts), Partial: true})
			h[name] = copyBuckets
		}
		results := append([]checks.Result{}, state.Results...)
		lastUpdated := state.LastUpdated
		stateMu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		body := map[string]any{"results": results, "history": h, "last_updated": lastUpdated, "refresh_interval": refreshInterval}
		if externalURL != "" {
			body["external_url"] = externalURL
		}
		_ = json.NewEncoder(w).Encode(body)
	}
}
