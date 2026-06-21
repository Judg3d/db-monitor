package checks

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"db-monitor/internal/config"
)

func TestPatroniHealthyCluster(t *testing.T) {
	host, port := patroniTestServer(t, http.StatusOK, `{
		"members": [
			{"name":"pg-1","role":"leader","state":"running"},
			{"name":"pg-2","role":"replica","state":"streaming"},
			{"name":"pg-3","role":"replica","state":"streaming"}
		]
	}`)

	result := Patroni(config.PatroniConfig{Host: host, Port: port, ExpectedNodes: 3})

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY; details=%v", result.Status, result.Details)
	}
	if len(result.Members) != 3 {
		t.Fatalf("Members = %d, want 3", len(result.Members))
	}
}

func TestPatroniNoLeaderIsDegraded(t *testing.T) {
	host, port := patroniTestServer(t, http.StatusOK, `{
		"members": [
			{"name":"pg-1","role":"replica","state":"streaming"}
		]
	}`)

	result := Patroni(config.PatroniConfig{Host: host, Port: port, ExpectedNodes: 1})

	if result.Status != "DEGRADED" {
		t.Fatalf("Status = %s, want DEGRADED", result.Status)
	}
}

func TestPatroniExpectedNodesMismatchIsDegraded(t *testing.T) {
	host, port := patroniTestServer(t, http.StatusOK, `{
		"members": [
			{"name":"pg-1","role":"leader","state":"running"}
		]
	}`)

	result := Patroni(config.PatroniConfig{Host: host, Port: port, ExpectedNodes: 3})

	if result.Status != "DEGRADED" {
		t.Fatalf("Status = %s, want DEGRADED", result.Status)
	}
}

func TestPatroniInvalidJSONIsError(t *testing.T) {
	host, port := patroniTestServer(t, http.StatusOK, `not-json`)

	result := Patroni(config.PatroniConfig{Host: host, Port: port})

	if result.Status != "ERROR" {
		t.Fatalf("Status = %s, want ERROR", result.Status)
	}
	if result.Error == nil {
		t.Fatal("Error = nil, want invalid response message")
	}
}

func TestPatroniNonSuccessResponseTriesNextHost(t *testing.T) {
	goodHost, goodPort := patroniTestServer(t, http.StatusOK, `{
		"members": [{"name":"pg-1","role":"leader","state":"running"}]
	}`)

	result := Patroni(config.PatroniConfig{Hosts: []string{"127.0.0.2", goodHost}, Port: goodPort, ExpectedNodes: 1})

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY", result.Status)
	}
}

func TestPatroniOversizedResponseIsUnreachable(t *testing.T) {
	host, port := patroniTestServer(t, http.StatusOK, strings.Repeat("x", int(patroniMaxBodyBytes)+1))

	result := Patroni(config.PatroniConfig{Host: host, Port: port})

	if result.Status != "UNREACHABLE" {
		t.Fatalf("Status = %s, want UNREACHABLE", result.Status)
	}
}

func patroniTestServer(t *testing.T, status int, clusterJSON string) (host string, port int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/cluster", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, clusterJSON)
	})
	server := &http.Server{Handler: mux}
	t.Cleanup(func() { _ = server.Close() })
	go func() { _ = server.Serve(listener) }()
	addr := listener.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port
}
