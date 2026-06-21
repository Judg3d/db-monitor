package checks

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"db-monitor/internal/config"
)

func Certificate(cfg config.CertificateConfig) Result {
	start := time.Now()
	name := cfg.Name
	if name == "" {
		name = "TLS Certificate"
	}
	result := Result{Name: name, Status: "UNKNOWN", Details: []string{}}
	port := cfg.Port
	if port == 0 {
		port = 443
	}
	warnDays := cfg.WarnDays
	if warnDays == 0 {
		warnDays = 30
	}
	for _, host := range hosts(cfg.Host, cfg.Hosts) {
		serverName := cfg.ServerName
		if serverName == "" {
			serverName = host
		}
		dialer := &net.Dialer{Timeout: 5 * time.Second}
		conn, err := tls.DialWithDialer(dialer, "tcp", fmt.Sprintf("%s:%d", host, port), &tls.Config{ServerName: serverName, InsecureSkipVerify: true})
		if err != nil {
			continue
		}
		state := conn.ConnectionState()
		_ = conn.Close()
		if len(state.PeerCertificates) == 0 {
			continue
		}
		expires := state.PeerCertificates[0].NotAfter
		days := int(time.Until(expires).Hours() / 24)
		result.CheckedHost = host
		result.Details = append(result.Details, fmt.Sprintf("%s expires in %d days (%s)", serverName, days, expires.Format("2006-01-02")))
		if days < 0 || days < warnDays {
			result.Status = "DEGRADED"
		} else {
			result.Status = "HEALTHY"
		}
		result.DurationMS = time.Since(start).Milliseconds()
		return result
	}
	msg := "Connection failed"
	result.Status = "UNREACHABLE"
	result.Error = &msg
	result.DurationMS = time.Since(start).Milliseconds()
	return result
}
