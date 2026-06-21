package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"db-monitor/internal/config"
	"db-monitor/internal/terminal"
	"db-monitor/internal/web"
)

func main() {
	if hasArg("--healthcheck") {
		if err := healthcheck(); err != nil {
			log.Fatalf("%v", err)
		}
		return
	}

	cfg, configDir, err := config.Load()
	if err != nil {
		log.Fatalf("%v", err)
	}

	if hasArg("--terminal") {
		terminal.Run(cfg)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := web.Run(ctx, cfg, configDir); err != nil && err != context.Canceled {
		log.Fatalf("%v", err)
	}
}

func healthcheck() error {
	url := os.Getenv("DB_MONITOR_HEALTHCHECK_URL")
	if url == "" {
		url = "http://127.0.0.1:8080/healthz"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("healthcheck returned %s", resp.Status)
	}
	return nil
}

func hasArg(arg string) bool {
	for _, a := range os.Args[1:] {
		if a == arg {
			return true
		}
	}
	return false
}
