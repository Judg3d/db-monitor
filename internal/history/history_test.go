package history

import (
	"testing"
	"time"

	"db-monitor/internal/checks"
)

func TestMajorityStatusWorstStatusWinsTie(t *testing.T) {
	got := MajorityStatus(map[string]int{"HEALTHY": 2, "DEGRADED": 2, "UNREACHABLE": 1})
	if got != "DEGRADED" {
		t.Fatalf("MajorityStatus tie = %s, want DEGRADED", got)
	}
}

func TestBucketKeyUsesSixHourWindow(t *testing.T) {
	dt := time.Date(2026, 4, 1, 7, 45, 0, 0, time.UTC)
	if got := BucketKey(dt); got != "2026-04-01 06:00" {
		t.Fatalf("BucketKey = %q, want 2026-04-01 06:00", got)
	}
}

func TestRecordCheckFinalisesRolledBucket(t *testing.T) {
	history := map[string][]Bucket{}
	current := map[string]CurrentBucket{
		"Garage S3": {Key: "2026-04-01 00:00", Counts: map[string]int{"HEALTHY": 2, "DEGRADED": 2}},
	}
	results := []checks.Result{{Name: "Garage S3", Status: "HEALTHY"}}
	now := time.Date(2026, 4, 1, 7, 0, 0, 0, time.UTC)

	saved := RecordCheck(results, history, current, now)
	if !saved {
		t.Fatal("RecordCheck saved = false, want true on bucket rollover")
	}
	if len(history["Garage S3"]) != 1 {
		t.Fatalf("history buckets = %d, want 1", len(history["Garage S3"]))
	}
	if history["Garage S3"][0].Status != "DEGRADED" {
		t.Fatalf("final status = %s, want DEGRADED", history["Garage S3"][0].Status)
	}
	if current["Garage S3"].Key != "2026-04-01 06:00" {
		t.Fatalf("current key = %s, want 2026-04-01 06:00", current["Garage S3"].Key)
	}
	if current["Garage S3"].Counts["HEALTHY"] != 1 {
		t.Fatalf("current HEALTHY count = %d, want 1", current["Garage S3"].Counts["HEALTHY"])
	}
}
