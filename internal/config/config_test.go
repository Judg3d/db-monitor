package config

import (
	"os"
	"strings"
	"testing"
)

func TestApplyDefaultsSetsMissingRefreshIntervalWebPortAndWebHost(t *testing.T) {
	cfg := Config{}
	ApplyDefaults(&cfg)
	if cfg.RefreshInterval != 60 {
		t.Fatalf("RefreshInterval = %d, want 60", cfg.RefreshInterval)
	}
	if cfg.WebPort != 8080 {
		t.Fatalf("WebPort = %d, want 8080", cfg.WebPort)
	}
	if cfg.WebHost != "0.0.0.0" {
		t.Fatalf("WebHost = %q, want 0.0.0.0", cfg.WebHost)
	}
}

func TestApplyDefaultsKeepsExplicitValues(t *testing.T) {
	cfg := Config{RefreshInterval: 15, WebHost: "127.0.0.1", WebPort: 9090}
	ApplyDefaults(&cfg)
	if cfg.RefreshInterval != 15 {
		t.Fatalf("RefreshInterval = %d, want 15", cfg.RefreshInterval)
	}
	if cfg.WebPort != 9090 {
		t.Fatalf("WebPort = %d, want 9090", cfg.WebPort)
	}
	if cfg.WebHost != "127.0.0.1" {
		t.Fatalf("WebHost = %q", cfg.WebHost)
	}
}

func TestExampleConfigParsesStrictly(t *testing.T) {
	data, err := os.ReadFile("../../config.example.yml")
	if err != nil {
		t.Fatalf("read config.example.yml: %v", err)
	}
	cfg, err := Parse(data)
	if err != nil {
		t.Fatalf("parse config.example.yml: %v", err)
	}
	if cfg.RefreshInterval <= 0 {
		t.Fatalf("RefreshInterval = %d, want positive", cfg.RefreshInterval)
	}
	if cfg.WebPort <= 0 {
		t.Fatalf("WebPort = %d, want positive", cfg.WebPort)
	}
	if cfg.Patroni == nil && cfg.MongoDB == nil && cfg.Garage == nil && len(cfg.Certificates) == 0 && len(cfg.Backups) == 0 {
		t.Fatal("expected at least one example check block")
	}
}

func TestParseRejectsUnknownKeys(t *testing.T) {
	_, err := Parse([]byte("refresh_interval: 60\nweb_port: 8080\nunknown_key: true\n"))
	if err == nil || !strings.Contains(err.Error(), "field unknown_key not found") {
		t.Fatalf("err = %v, want unknown key error", err)
	}
}

func TestValidateRejectsInvalidPortAndMissingHosts(t *testing.T) {
	if err := Validate(Config{RefreshInterval: 60, WebPort: 70000}); err == nil {
		t.Fatal("expected invalid web_port error")
	}
	if err := Validate(Config{RefreshInterval: 60, WebPort: 8080, Patroni: &PatroniConfig{}}); err == nil {
		t.Fatal("expected missing patroni host error")
	}
}

func TestValidateExternalURL(t *testing.T) {
	cfg := Config{RefreshInterval: 60, WebPort: 8080, ExternalURL: "not absolute"}
	if err := Validate(cfg); err == nil {
		t.Fatal("expected invalid external_url error")
	}
}
