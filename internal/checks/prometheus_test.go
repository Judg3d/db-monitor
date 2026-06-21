package checks

import "testing"

func TestParsePrometheusFirstMetricValue(t *testing.T) {
	metrics := ParsePrometheus(`# HELP cluster_healthy health
cluster_healthy 1
cluster_connected_nodes{zone="a"} 3
cluster_connected_nodes{zone="b"} 2
bad line
scientific 1.25e+03
`)

	if metrics["cluster_healthy"] != 1 {
		t.Fatalf("cluster_healthy = %v, want 1", metrics["cluster_healthy"])
	}
	if metrics["cluster_connected_nodes"] != 3 {
		t.Fatalf("first cluster_connected_nodes = %v, want 3", metrics["cluster_connected_nodes"])
	}
	if metrics["scientific"] != 1250 {
		t.Fatalf("scientific = %v, want 1250", metrics["scientific"])
	}
}
