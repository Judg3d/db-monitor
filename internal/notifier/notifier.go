package notifier

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"
	"time"

	"db-monitor/internal/checks"
	"db-monitor/internal/config"
)

type Notifier struct {
	token                 string
	chatID                any
	lagAlertBytes         int64
	alertAfterFailures    int
	recoverAfterSuccesses int
	firing                map[string]bool
	failureCounts         map[string]int
	recoveryCounts        map[string]int
	client                *http.Client
	sendFunc              func(message string)
}

func New(cfg config.NotificationConfig) (*Notifier, error) {
	token, err := checks.ReadSecret(cfg.TokenFile)
	if err != nil {
		return nil, err
	}
	lagBytes := cfg.LagAlertBytes
	if lagBytes == 0 {
		lagBytes = 52428800
	}
	alertAfter := cfg.AlertAfterFailures
	if alertAfter <= 0 {
		alertAfter = 1
	}
	recoverAfter := cfg.RecoverAfterSuccesses
	if recoverAfter <= 0 {
		recoverAfter = 1
	}
	n := &Notifier{
		token: token, chatID: cfg.ChatID, lagAlertBytes: lagBytes,
		alertAfterFailures: alertAfter, recoverAfterSuccesses: recoverAfter,
		firing: map[string]bool{}, failureCounts: map[string]int{}, recoveryCounts: map[string]int{},
		client: &http.Client{Timeout: 10 * time.Second},
	}
	n.sendFunc = n.sendTelegram
	return n, nil
}

func (n *Notifier) sendTelegram(message string) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.token)
	resp, err := checks.PostJSON(n.client, url, map[string]any{"chat_id": n.chatID, "text": message, "parse_mode": "HTML"})
	if err != nil {
		log.Printf("Telegram send error: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("Telegram send failed: %s", resp.Status)
	}
}

func esc(value string) string { return html.EscapeString(value) }

func (n *Notifier) alert(alertID, message string) {
	n.failureCounts[alertID]++
	n.recoveryCounts[alertID] = 0
	if !n.firing[alertID] && n.failureCounts[alertID] >= n.alertAfterFailures {
		n.firing[alertID] = true
		log.Printf("ALERT [%s]: %s", alertID, message)
		if n.sendFunc != nil {
			n.sendFunc("🔴 <b>ALERT</b>\n" + message)
		}
	}
}

func (n *Notifier) recover(alertID, message string) {
	n.failureCounts[alertID] = 0
	if n.firing[alertID] {
		n.recoveryCounts[alertID]++
		if n.recoveryCounts[alertID] >= n.recoverAfterSuccesses {
			n.firing[alertID] = false
			log.Printf("RECOVERY [%s]: %s", alertID, message)
			if n.sendFunc != nil {
				n.sendFunc("✅ <b>RECOVERY</b>\n" + message)
			}
		}
	} else {
		n.recoveryCounts[alertID] = 0
	}
}

func (n *Notifier) ProcessResults(results []checks.Result) {
	for _, r := range results {
		switch {
		case strings.Contains(r.Name, "Patroni"):
			n.checkPatroni(r)
		case strings.Contains(r.Name, "MongoDB"):
			n.checkMongoDB(r)
		case strings.Contains(r.Name, "Garage"):
			n.checkGarage(r)
		}
	}
}

func (n *Notifier) checkPatroni(result checks.Result) {
	aid := "patroni:unreachable"
	if result.Status == "UNREACHABLE" {
		n.alert(aid, "PostgreSQL (Patroni) is unreachable — all nodes failed to respond.")
		return
	}
	n.recover(aid, "PostgreSQL (Patroni) is reachable again.")

	leader := ""
	for _, m := range result.Members {
		if checks.StringValue(m["role"]) == "leader" {
			leader = checks.StringValue(m["name"])
			break
		}
	}
	aid = "patroni:no_leader"
	if leader == "" {
		n.alert(aid, "PostgreSQL cluster has no leader elected.")
	} else {
		n.recover(aid, "PostgreSQL cluster has a leader again.")
	}

	for _, m := range result.Members {
		name := checks.StringValue(m["name"])
		state := checks.StringValue(m["state"])
		role := checks.StringValue(m["role"])
		aid = fmt.Sprintf("patroni:node:%s:down", name)
		if state != "running" && state != "streaming" {
			n.alert(aid, fmt.Sprintf("PostgreSQL node <b>%s</b> is in state <b>%s</b>.", esc(name), esc(state)))
		} else {
			n.recover(aid, fmt.Sprintf("PostgreSQL node <b>%s</b> is back to <b>%s</b>.", esc(name), esc(state)))
		}
		if role != "leader" {
			replayLag := checks.Int64Value(m["replay_lag"])
			aidLag := fmt.Sprintf("patroni:node:%s:lag", name)
			lagMB := float64(replayLag) / 1048576
			if replayLag > n.lagAlertBytes {
				n.alert(aidLag, fmt.Sprintf("PostgreSQL node <b>%s</b> replication lag is <b>%.1f MB</b> (threshold: %d MB).", esc(name), lagMB, n.lagAlertBytes/1048576))
			} else {
				n.recover(aidLag, fmt.Sprintf("PostgreSQL node <b>%s</b> replication lag is back within threshold (%.1f MB).", esc(name), lagMB))
			}
		}
	}
}

func (n *Notifier) checkMongoDB(result checks.Result) {
	aid := "mongodb:unreachable"
	if result.Status == "UNREACHABLE" {
		n.alert(aid, "MongoDB replica set is unreachable — all nodes failed to respond.")
		return
	}
	n.recover(aid, "MongoDB replica set is reachable again.")
	hasPrimary := false
	for _, m := range result.Members {
		if checks.StringValue(m["stateStr"]) == "PRIMARY" {
			hasPrimary = true
			break
		}
	}
	aid = "mongodb:no_primary"
	if !hasPrimary {
		n.alert(aid, "MongoDB replica set has no PRIMARY.")
	} else {
		n.recover(aid, "MongoDB replica set has a PRIMARY again.")
	}
	for _, m := range result.Members {
		name := strings.Split(defaultString(checks.StringValue(m["name"]), "?"), ":")[0]
		aid = fmt.Sprintf("mongodb:node:%s:down", name)
		if checks.IntValue(m["health"]) != 1 {
			state := defaultString(checks.StringValue(m["stateStr"]), "UNKNOWN")
			n.alert(aid, fmt.Sprintf("MongoDB node <b>%s</b> is unhealthy (state: <b>%s</b>).", esc(name), esc(state)))
		} else {
			n.recover(aid, fmt.Sprintf("MongoDB node <b>%s</b> is healthy again.", esc(name)))
		}
	}
}

func (n *Notifier) checkGarage(result checks.Result) {
	aid := "garage:unreachable"
	if result.Status == "UNREACHABLE" {
		n.alert(aid, "Garage S3 is unreachable — all nodes failed to respond.")
		return
	}
	n.recover(aid, "Garage S3 is reachable again.")
	for _, node := range result.Nodes {
		aid = fmt.Sprintf("garage:node:%s:down", node.Name)
		if !node.Connected {
			n.alert(aid, fmt.Sprintf("Garage S3 node <b>%s</b> is disconnected from the cluster.", esc(node.Name)))
		} else {
			n.recover(aid, fmt.Sprintf("Garage S3 node <b>%s</b> is connected again.", esc(node.Name)))
		}
	}
	aid = "garage:unhealthy"
	if result.ClusterHealthy != nil && !*result.ClusterHealthy {
		n.alert(aid, "Garage S3 cluster reports unhealthy status.")
	} else if result.ClusterHealthy != nil && *result.ClusterHealthy {
		n.recover(aid, "Garage S3 cluster is healthy again.")
	}
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
