package checks

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"db-monitor/internal/config"
)

const patroniMaxBodyBytes int64 = 1 << 20

func Patroni(cfg config.PatroniConfig) (result Result) {
	start := time.Now()
	result = Result{Name: "PostgreSQL (Patroni)", Status: "UNKNOWN", Details: []string{}}
	defer func() { result.DurationMS = time.Since(start).Milliseconds() }()
	port := cfg.Port
	if port == 0 {
		port = 8008
	}
	log.Printf("Checking Patroni...")
	host, body, err := firstRespondingHost(hosts(cfg.Host, cfg.Hosts), port, "/cluster", 5*time.Second, cfg.UseTLS, cfg.TLSSkipVerify, patroniMaxBodyBytes, nil)
	if err != nil {
		msg := "Connection failed"
		result.Status = "UNREACHABLE"
		result.Error = &msg
		log.Printf("Patroni: UNREACHABLE — %v", err)
		return result
	}
	result.CheckedHost = host

	var payload struct {
		Members []map[string]any `json:"members"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		msg := "Invalid response"
		result.Status = "ERROR"
		result.Error = &msg
		log.Printf("Patroni: ERROR — invalid JSON: %v", err)
		return result
	}
	if payload.Members == nil {
		msg := "Invalid response"
		result.Status = "ERROR"
		result.Error = &msg
		log.Printf("Patroni: ERROR — missing members")
		return result
	}

	members := payload.Members
	total := len(members)
	healthy := 0
	leader := "none"
	for _, m := range members {
		state := StringValue(m["state"])
		role := StringValue(m["role"])
		if state == "running" || state == "streaming" {
			healthy++
		}
		if role == "leader" {
			leader = StringValue(m["name"])
		}
	}
	if healthy == total && leader != "none" && (cfg.ExpectedNodes == 0 || total >= cfg.ExpectedNodes) {
		result.Status = "HEALTHY"
	} else {
		result.Status = "DEGRADED"
	}
	result.Details = append(result.Details, fmt.Sprintf("Leader: %s  Members: %d/%d", leader, healthy, total))
	for _, m := range members {
		name := defaultString(StringValue(m["name"]), "?")
		role := defaultString(StringValue(m["role"]), "?")
		state := defaultString(StringValue(m["state"]), "?")
		lag := m["lag"]
		lagStr := ""
		if !isEmptyLag(lag) {
			lagStr = fmt.Sprintf(" (lag: %v)", lag)
		}
		prefix := strings.ToUpper(state)
		if role == "leader" {
			prefix = "PRIMARY"
		}
		icon := "✗"
		if state == "running" || state == "streaming" {
			icon = "✓"
		}
		result.Details = append(result.Details, fmt.Sprintf("  %s %s: %s%s", icon, name, prefix, lagStr))
	}
	result.Members = members
	log.Printf("Patroni: %s — leader=%s members=%d/%d (via %s)", result.Status, leader, healthy, total, host)
	return result
}
