package checks

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"db-monitor/internal/config"
)

func TestCertificateHealthy(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(server.Close)
	host, port := splitHostPort(t, server.Listener.Addr().String())
	cert := server.Certificate()
	serverName := "example.test"
	if len(cert.DNSNames) > 0 {
		serverName = cert.DNSNames[0]
	}
	result := Certificate(config.CertificateConfig{Name: "cert", Host: host, Port: port, ServerName: serverName, WarnDays: 1})
	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY; details=%v error=%v", result.Status, result.Details, result.Error)
	}
}

func TestCertificateUnreachable(t *testing.T) {
	result := Certificate(config.CertificateConfig{Name: "cert", Host: "127.0.0.1", Port: 1})
	if result.Status != "UNREACHABLE" {
		t.Fatalf("Status = %s, want UNREACHABLE", result.Status)
	}
}

func splitHostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	var port int
	if _, err := fmt.Sscan(portStr, &port); err != nil {
		t.Fatalf("parse port: %v", err)
	}
	return host, port
}
