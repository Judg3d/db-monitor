package checks

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"db-monitor/internal/config"
)

const garageMaxBodyBytes int64 = 5 << 20

func Garage(cfg config.GarageConfig) Result {
	start := time.Now()
	result := Result{Name: "Garage S3", Status: "UNKNOWN", Details: []string{}}
	garageHosts := hosts(cfg.Host, cfg.Hosts)
	port := cfg.AdminPort
	if port == 0 {
		port = 3903
	}
	nodeNames := cfg.NodeNames
	if len(nodeNames) == 0 {
		nodeNames = garageHosts
	}
	log.Printf("Checking Garage S3...")

	if cfg.CredentialFile != "" {
		token, err := ReadSecret(cfg.CredentialFile)
		if err != nil {
			msg := "Connection failed"
			result.Status = "UNREACHABLE"
			result.Error = &msg
			result.DurationMS = time.Since(start).Milliseconds()
			log.Printf("Garage S3: UNREACHABLE — %v", err)
			return result
		}
		host, body, err := firstRespondingHost(garageHosts, port, "/metrics", 5*time.Second, false, false, garageMaxBodyBytes, map[string]string{"Authorization": "Bearer " + token})
		if err != nil {
			msg := "Connection failed"
			result.Status = "UNREACHABLE"
			result.Error = &msg
			if strings.Contains(err.Error(), "response body exceeded") {
				msg = "Invalid response"
				result.Status = "ERROR"
				result.Error = &msg
			}
			result.DurationMS = time.Since(start).Milliseconds()
			log.Printf("Garage S3: %s — %v", result.Status, err)
			return result
		}
		result = evaluateGarageMetrics(string(body), cfg.ExpectedNodes)
		if len(result.Nodes) == 0 {
			populateGarageHealthDetails(&result, garageHosts, nodeNames, port)
		}
		result.CheckedHost = host
		result.DurationMS = time.Since(start).Milliseconds()
		log.Printf("Garage S3: %s — metrics checked via %s", result.Status, host)
		return result
	}

	up, down := []string{}, []string{}
	client := &http.Client{Timeout: 5 * time.Second}
	for i, host := range garageHosts {
		name := host
		if i < len(nodeNames) {
			name = nodeNames[i]
		}
		resp, err := client.Get(fmt.Sprintf("http://%s:%d/health", host, port))
		if err == nil && resp.Body != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if result.CheckedHost == "" {
				result.CheckedHost = host
			}
			up = append(up, name)
		} else {
			down = append(down, name)
		}
	}
	total := len(garageHosts)
	if len(up) == total {
		result.Status = "HEALTHY"
	} else if len(up) > 0 {
		result.Status = "DEGRADED"
	} else {
		result.Status = "UNREACHABLE"
	}
	result.Details = append(result.Details, fmt.Sprintf("Nodes up: %d/%d", len(up), total))
	for _, name := range up {
		result.Details = append(result.Details, fmt.Sprintf("  ✓ %s: healthy", name))
		result.Nodes = append(result.Nodes, GarageNode{Name: name, Connected: true})
	}
	for _, name := range down {
		result.Details = append(result.Details, fmt.Sprintf("  ✗ %s: DOWN", name))
		result.Nodes = append(result.Nodes, GarageNode{Name: name, Connected: false})
	}
	clusterHealthy := len(up) == total
	result.ClusterHealthy = &clusterHealthy
	result.DurationMS = time.Since(start).Milliseconds()
	log.Printf("Garage S3: %s — %d/%d nodes up", result.Status, len(up), total)
	return result
}

func populateGarageHealthDetails(result *Result, garageHosts []string, nodeNames []string, port int) {
	up, down := []string{}, []string{}
	client := &http.Client{Timeout: 5 * time.Second}
	for i, host := range garageHosts {
		name := host
		if i < len(nodeNames) {
			name = nodeNames[i]
		}
		resp, err := client.Get(fmt.Sprintf("http://%s:%d/health", host, port))
		if err == nil && resp.Body != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			up = append(up, name)
		} else {
			down = append(down, name)
		}
	}
	for _, name := range up {
		result.Details = append(result.Details, fmt.Sprintf("  ✓ %s: healthy", name))
		result.Nodes = append(result.Nodes, GarageNode{Name: name, Connected: true})
	}
	for _, name := range down {
		result.Details = append(result.Details, fmt.Sprintf("  ✗ %s: DOWN", name))
		result.Nodes = append(result.Nodes, GarageNode{Name: name, Connected: false})
	}
}

func evaluateGarageMetrics(text string, expectedNodes int) Result {
	result := Result{Name: "Garage S3", Status: "UNKNOWN", Details: []string{}}
	m := ParsePrometheus(text)
	healthy := int(m["cluster_healthy"])
	connected := int(m["cluster_connected_nodes"])
	known := int(m["cluster_known_nodes"])
	partsOK := int(m["cluster_partitions_all_ok"])
	partsTotal := int(m["cluster_partitions"])
	storageOK := int(m["cluster_storage_nodes_ok"])
	storage := int(m["cluster_storage_nodes"])
	if known == 0 && connected == 0 && !strings.Contains(text, "cluster_known_nodes") {
		msg := "Invalid response"
		result.Status = "ERROR"
		result.Error = &msg
		return result
	}
	isHealthy := healthy != 0 && connected == known && known >= expectedNodes
	if isHealthy {
		result.Status = "HEALTHY"
	} else {
		result.Status = "DEGRADED"
	}
	result.Details = append(result.Details, fmt.Sprintf("Nodes: %d/%d  Partitions: %d/%d  Storage: %d/%d", connected, known, partsOK, partsTotal, storageOK, storage))
	result.Nodes = parseGarageNodes(text)
	result.ClusterHealthy = &isHealthy
	for _, node := range result.Nodes {
		icon := "✗"
		state := "DOWN"
		if node.Connected {
			icon = "✓"
			state = "connected"
		}
		result.Details = append(result.Details, fmt.Sprintf("  %s %s: %s", icon, node.Name, state))
	}
	return result
}

var garageNodeRE = regexp.MustCompile(`^cluster_layout_node_connected\{.*?role_zone="([^"]+)".*?\}\s+([01])$`)

func parseGarageNodes(text string) []GarageNode {
	nodes := []GarageNode{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		match := garageNodeRE.FindStringSubmatch(line)
		if len(match) == 3 {
			nodes = append(nodes, GarageNode{Name: match[1], Connected: match[2] == "1"})
		}
	}
	return nodes
}
