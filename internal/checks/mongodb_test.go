package checks

import "testing"

func TestEvaluateMongoReplicaSetHealthy(t *testing.T) {
	result := evaluateMongoReplicaSet([]map[string]any{
		{"name": "mongo-1:27017", "health": 1, "stateStr": "PRIMARY"},
		{"name": "mongo-2:27017", "health": 1, "stateStr": "SECONDARY"},
	}, 2)

	if result.Status != "HEALTHY" {
		t.Fatalf("Status = %s, want HEALTHY; details=%v", result.Status, result.Details)
	}
	if len(result.Members) != 2 {
		t.Fatalf("Members = %d, want 2", len(result.Members))
	}
}

func TestEvaluateMongoReplicaSetNoPrimaryIsDegraded(t *testing.T) {
	result := evaluateMongoReplicaSet([]map[string]any{
		{"name": "mongo-1:27017", "health": 1, "stateStr": "SECONDARY"},
	}, 1)

	if result.Status != "DEGRADED" {
		t.Fatalf("Status = %s, want DEGRADED", result.Status)
	}
}

func TestEvaluateMongoReplicaSetExpectedNodesMismatchIsDegraded(t *testing.T) {
	result := evaluateMongoReplicaSet([]map[string]any{
		{"name": "mongo-1:27017", "health": 1, "stateStr": "PRIMARY"},
	}, 2)

	if result.Status != "DEGRADED" {
		t.Fatalf("Status = %s, want DEGRADED", result.Status)
	}
}
