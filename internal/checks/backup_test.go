package checks

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"db-monitor/internal/config"
)

func TestBackupFreshnessHealthyAndStale(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup.dump")
	if err := os.WriteFile(path, []byte("ok"), 0o600); err != nil {
		t.Fatalf("write backup: %v", err)
	}
	fresh := Backup(config.BackupConfig{Name: "backup", Path: path, MaxAgeHours: 1})
	if fresh.Status != "HEALTHY" {
		t.Fatalf("fresh Status = %s, want HEALTHY", fresh.Status)
	}
	old := time.Now().Add(-3 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	stale := Backup(config.BackupConfig{Name: "backup", Path: path, MaxAgeHours: 1})
	if stale.Status != "DEGRADED" {
		t.Fatalf("stale Status = %s, want DEGRADED", stale.Status)
	}
}

func TestBackupMissingIsError(t *testing.T) {
	result := Backup(config.BackupConfig{Name: "backup", Path: filepath.Join(t.TempDir(), "missing"), MaxAgeHours: 1})
	if result.Status != "ERROR" {
		t.Fatalf("Status = %s, want ERROR", result.Status)
	}
}
