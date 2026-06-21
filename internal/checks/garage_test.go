package checks

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"db-monitor/internal/config"
)

func TestGarageHealthModeSingleNodeHealthy(t *testing.T) {
	host, port := healthServer(t, http.StatusOK)

	result := Garage(config.GarageConfig{Host: host, AdminPort: port, ExpectedNodes: 1})

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY; details=%v", result.Status, result.Details)
	}
	if len(result.Nodes) != 1 || !result.Nodes[0].Connected {
		t.Fatalf("Nodes = %+v, want one connected node", result.Nodes)
	}
	if result.ClusterHealthy == nil || !*result.ClusterHealthy {
		t.Fatalf("ClusterHealthy = %v, want true", result.ClusterHealthy)
	}
}

func TestGarageHealthModeAllDownIsUnreachable(t *testing.T) {
	result := Garage(config.GarageConfig{Host: "127.0.0.1", AdminPort: 1})

	if result.Status != "UNREACHABLE" {
		t.Fatalf("Status = %s, want UNREACHABLE", result.Status)
	}
}

func TestGarageMetricsHealthyCluster(t *testing.T) {
	result := evaluateGarageMetrics(`
cluster_healthy 1
cluster_connected_nodes 3
cluster_known_nodes 3
cluster_partitions_all_ok 16
cluster_partitions 16
cluster_storage_nodes_ok 3
cluster_storage_nodes 3
cluster_layout_node_connected{role_zone="garage-1"} 1
cluster_layout_node_connected{role_zone="garage-2"} 1
cluster_layout_node_connected{role_zone="garage-3"} 1
`, 3)

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY", result.Status)
	}
	if len(result.Nodes) != 3 {
		t.Fatalf("Nodes = %d, want 3", len(result.Nodes))
	}
	if result.ClusterHealthy == nil || !*result.ClusterHealthy {
		t.Fatalf("ClusterHealthy = %v, want true", result.ClusterHealthy)
	}
}

func TestGarageMetricsExpectedNodesMismatchIsDegraded(t *testing.T) {
	result := evaluateGarageMetrics(`
cluster_healthy 1
cluster_connected_nodes 2
cluster_known_nodes 2
cluster_partitions_all_ok 16
cluster_partitions 16
cluster_storage_nodes_ok 2
cluster_storage_nodes 2
`, 3)

	if result.Status != "DEGRADED" {
		t.Fatalf("Status = %s, want DEGRADED", result.Status)
	}
	if result.ClusterHealthy == nil || *result.ClusterHealthy {
		t.Fatalf("ClusterHealthy = %v, want false", result.ClusterHealthy)
	}
}

func TestGarageMetricsFallsBackToHealthForNodeDetails(t *testing.T) {
	host, port := garageMetricsAndHealthServer(t, `
cluster_healthy 1
cluster_connected_nodes 1
cluster_known_nodes 1
cluster_partitions_all_ok 16
cluster_partitions 16
cluster_storage_nodes_ok 1
cluster_storage_nodes 1
`)
	tokenFile := filepath.Join(t.TempDir(), "garage-token")
	if err := os.WriteFile(tokenFile, []byte("token"), 0o600); err != nil {
		t.Fatalf("write token: %v", err)
	}

	result := Garage(config.GarageConfig{Host: host, NodeNames: []string{"garages3-1"}, AdminPort: port, ExpectedNodes: 1, CredentialFile: tokenFile})

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY; details=%v", result.Status, result.Details)
	}
	if len(result.Nodes) != 1 || !result.Nodes[0].Connected || result.Nodes[0].Name != "garages3-1" {
		t.Fatalf("Nodes = %+v, want garages3-1 connected", result.Nodes)
	}
	found := false
	for _, detail := range result.Details {
		if strings.Contains(detail, "garages3-1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("details = %v, want individual node detail", result.Details)
	}
}

func healthServer(t *testing.T, status int) (host string, port int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	})
	server := &http.Server{Handler: mux}
	t.Cleanup(func() { _ = server.Close() })
	go func() { _ = server.Serve(listener) }()
	addr := listener.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port
}

func garageMetricsAndHealthServer(t *testing.T, metrics string) (host string, port int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, metrics)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	server := &http.Server{Handler: mux}
	t.Cleanup(func() { _ = server.Close() })
	go func() { _ = server.Serve(listener) }()
	addr := listener.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port
}
