package checks

import (
	"fmt"
	"os"
	"time"

	"db-monitor/internal/config"
)

func Backup(cfg config.BackupConfig) Result {
	start := time.Now()
	name := cfg.Name
	if name == "" {
		name = "Backup Freshness"
	}
	result := Result{Name: name, Status: "UNKNOWN", Details: []string{}}
	info, err := os.Stat(cfg.Path)
	if err != nil {
		msg := "Backup file missing or unreadable"
		result.Status = "ERROR"
		result.Error = &msg
		result.DurationMS = time.Since(start).Milliseconds()
		return result
	}
	age := time.Since(info.ModTime())
	maxAge := time.Duration(cfg.MaxAgeHours) * time.Hour
	result.Details = append(result.Details, fmt.Sprintf("%s age %.1fh (max %dh)", cfg.Path, age.Hours(), cfg.MaxAgeHours))
	if age <= maxAge {
		result.Status = "HEALTHY"
	} else {
		result.Status = "DEGRADED"
	}
	result.DurationMS = time.Since(start).Milliseconds()
	return result
}
