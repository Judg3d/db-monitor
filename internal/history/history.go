package history

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	"db-monitor/internal/checks"
)

const (
	MaxBuckets  = 56
	BucketHours = 6
)

var statusPriority = map[string]int{
	"UNREACHABLE": 0,
	"ERROR":       1,
	"DEGRADED":    2,
	"HEALTHY":     3,
	"UNKNOWN":     4,
}

type Bucket struct {
	Key     string `json:"key"`
	Status  string `json:"status"`
	Partial bool   `json:"partial,omitempty"`
}

type CurrentBucket struct {
	Key    string         `json:"key"`
	Counts map[string]int `json:"counts"`
}

func BucketKey(dt time.Time) string {
	hour := (dt.Hour() / BucketHours) * BucketHours
	return dt.Format("2006-01-02 ") + fmt.Sprintf("%02d:00", hour)
}

func MajorityStatus(counts map[string]int) string {
	if len(counts) == 0 {
		return "UNKNOWN"
	}
	maxCount := -1
	for _, c := range counts {
		if c > maxCount {
			maxCount = c
		}
	}
	candidates := make([]string, 0)
	for s, c := range counts {
		if c == maxCount {
			candidates = append(candidates, s)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return statusPriorityValue(candidates[i]) < statusPriorityValue(candidates[j])
	})
	return candidates[0]
}

func statusPriorityValue(status string) int {
	if p, ok := statusPriority[status]; ok {
		return p
	}
	return 99
}

func Load(path string) map[string][]Bucket {
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string][]Bucket{}
	}
	var history map[string][]Bucket
	if err := json.Unmarshal(data, &history); err != nil {
		log.Printf("Could not load history file: %v", err)
		return map[string][]Bucket{}
	}
	return history
}

func Save(path string, history map[string][]Bucket) {
	data, err := json.Marshal(history)
	if err != nil {
		log.Printf("Could not encode history file: %v", err)
		return
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		log.Printf("Could not save history file: %v", err)
	}
}

func RecordCheck(results []checks.Result, bucketHistory map[string][]Bucket, currentBuckets map[string]CurrentBucket, now time.Time) bool {
	key := BucketKey(now)
	saved := false
	for _, r := range results {
		name := r.Name
		cb, ok := currentBuckets[name]
		if !ok {
			cb = CurrentBucket{Key: key, Counts: map[string]int{}}
		}
		if cb.Counts == nil {
			cb.Counts = map[string]int{}
		}
		if cb.Key != key {
			oldStatus := MajorityStatus(cb.Counts)
			bucketHistory[name] = append(bucketHistory[name], Bucket{Key: cb.Key, Status: oldStatus})
			if len(bucketHistory[name]) > MaxBuckets {
				bucketHistory[name] = bucketHistory[name][len(bucketHistory[name])-MaxBuckets:]
			}
			log.Printf("Bucket finalised: %s [%s] → %s", name, cb.Key, oldStatus)
			cb.Key = key
			cb.Counts = map[string]int{}
			saved = true
		}
		cb.Counts[r.Status]++
		currentBuckets[name] = cb
	}
	return saved
}
