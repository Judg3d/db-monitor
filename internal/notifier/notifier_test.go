package notifier

import (
	"strings"
	"testing"

	"db-monitor/internal/checks"
)

func newTestNotifier(sent *[]string) *Notifier {
	return &Notifier{
		lagAlertBytes:         52428800,
		alertAfterFailures:    1,
		recoverAfterSuccesses: 1,
		firing:                map[string]bool{},
		failureCounts:         map[string]int{},
		recoveryCounts:        map[string]int{},
		sendFunc:              func(message string) { *sent = append(*sent, message) },
	}
}

func TestNotifierSendsOneAlertUntilRecovery(t *testing.T) {
	sent := []string{}
	n := newTestNotifier(&sent)

	unreachable := checks.Result{Name: "Garage S3", Status: "UNREACHABLE"}
	n.ProcessResults([]checks.Result{unreachable})
	n.ProcessResults([]checks.Result{unreachable})
	if len(sent) != 1 {
		t.Fatalf("sent alerts = %d, want 1", len(sent))
	}
	if !strings.Contains(sent[0], "ALERT") {
		t.Fatalf("first message = %q, want alert", sent[0])
	}

	healthy := true
	n.ProcessResults([]checks.Result{{Name: "Garage S3", Status: "HEALTHY", ClusterHealthy: &healthy}})
	if len(sent) != 2 {
		t.Fatalf("sent messages after recovery = %d, want 2", len(sent))
	}
	if !strings.Contains(sent[1], "RECOVERY") {
		t.Fatalf("second message = %q, want recovery", sent[1])
	}
}

func TestNotifierEscapesDynamicHTML(t *testing.T) {
	sent := []string{}
	n := newTestNotifier(&sent)
	n.ProcessResults([]checks.Result{{Name: "Garage S3", Status: "DEGRADED", Nodes: []checks.GarageNode{{Name: `<img src=x onerror=alert(1)>`, Connected: false}}}})
	if len(sent) != 1 {
		t.Fatalf("sent = %d, want 1", len(sent))
	}
	if strings.Contains(sent[0], "<img") {
		t.Fatalf("message contains raw tag: %q", sent[0])
	}
	if !strings.Contains(sent[0], "&lt;img") {
		t.Fatalf("message missing escaped tag: %q", sent[0])
	}
}

func TestNotifierDebounceThresholds(t *testing.T) {
	sent := []string{}
	n := newTestNotifier(&sent)
	n.alertAfterFailures = 2
	n.recoverAfterSuccesses = 2
	bad := checks.Result{Name: "Garage S3", Status: "UNREACHABLE"}
	n.ProcessResults([]checks.Result{bad})
	if len(sent) != 0 {
		t.Fatalf("sent after one failure = %d, want 0", len(sent))
	}
	n.ProcessResults([]checks.Result{bad})
	if len(sent) != 1 {
		t.Fatalf("sent after two failures = %d, want 1", len(sent))
	}
	healthy := true
	good := checks.Result{Name: "Garage S3", Status: "HEALTHY", ClusterHealthy: &healthy}
	n.ProcessResults([]checks.Result{good})
	if len(sent) != 1 {
		t.Fatalf("sent after one recovery = %d, want 1", len(sent))
	}
	n.ProcessResults([]checks.Result{good})
	if len(sent) != 2 {
		t.Fatalf("sent after two recoveries = %d, want 2", len(sent))
	}
}
