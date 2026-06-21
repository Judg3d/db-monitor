package checks

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func hosts(primary string, list []string) []string {
	if len(list) > 0 {
		return list
	}
	if primary != "" {
		return []string{primary}
	}
	return nil
}

func ReadSecret(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("secret file %s has permissions %03o; too permissive, require owner-only permissions such as 600", path, info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func firstRespondingHost(hosts []string, port int, path string, timeout time.Duration, useTLS bool, tlsSkipVerify bool, maxBodyBytes int64, headers map[string]string) (string, []byte, error) {
	if len(hosts) == 0 {
		return "", nil, errors.New("no hosts configured")
	}
	scheme := "http"
	transport := http.DefaultTransport
	if useTLS {
		scheme = "https"
		transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: tlsSkipVerify}}
	}
	client := &http.Client{Timeout: timeout, Transport: transport}
	var lastErr error
	for _, host := range hosts {
		url := fmt.Sprintf("%s://%s:%d%s", scheme, host, port, path)
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			lastErr = err
			continue
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := readBounded(resp.Body, maxBodyBytes)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("%s returned %s", host, resp.Status)
			continue
		}
		return host, body, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no response")
	}
	return "", nil, fmt.Errorf("all hosts unreachable: %w", lastErr)
}

func readBounded(r io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return io.ReadAll(r)
	}
	limited := io.LimitReader(r, maxBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("response body exceeded %d bytes", maxBytes)
	}
	return body, nil
}

func PostJSON(client *http.Client, url string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return client.Post(url, "application/json", bytes.NewReader(body))
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func StringValue(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
}

func IntValue(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int32:
		return int(x)
	case int64:
		return int(x)
	case float64:
		return int(x)
	case float32:
		return int(x)
	case bool:
		if x {
			return 1
		}
	}
	return 0
}

func Int64Value(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	case float32:
		return int64(x)
	case string:
		var parsed int64
		fmt.Sscan(x, &parsed)
		return parsed
	}
	return 0
}

func isEmptyLag(v any) bool {
	if v == nil {
		return true
	}
	s := strings.TrimSpace(fmt.Sprintf("%v", v))
	return s == "" || s == "0" || s == "0.0"
}

func bsonArrayMaps(value any) []map[string]any {
	members := []map[string]any{}
	switch arr := value.(type) {
	case bson.A:
		for _, item := range arr {
			members = appendBsonMap(members, item)
		}
	case []any:
		for _, item := range arr {
			members = appendBsonMap(members, item)
		}
	}
	return members
}

func appendBsonMap(members []map[string]any, item any) []map[string]any {
	switch m := item.(type) {
	case bson.M:
		members = append(members, map[string]any(m))
	case map[string]any:
		members = append(members, m)
	case bson.D:
		converted := map[string]any{}
		for _, e := range m {
			converted[e.Key] = e.Value
		}
		members = append(members, converted)
	}
	return members
}
