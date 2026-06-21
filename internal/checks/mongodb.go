package checks

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"db-monitor/internal/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func MongoDB(cfg config.MongoDBConfig) Result {
	start := time.Now()
	result := Result{Name: "MongoDB Replica Set", Status: "UNKNOWN", Details: []string{}}
	port := cfg.Port
	if port == 0 {
		port = 27017
	}
	log.Printf("Checking MongoDB...")
	password, err := ReadSecret(cfg.CredentialFile)
	if err != nil {
		msg := "Connection failed"
		result.Status = "UNREACHABLE"
		result.Error = &msg
		result.DurationMS = time.Since(start).Milliseconds()
		log.Printf("MongoDB: UNREACHABLE — %v", err)
		return result
	}

	var rsStatus bson.M
	var lastErr error
	for _, host := range hosts(cfg.Host, cfg.Hosts) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		uri := fmt.Sprintf("mongodb://%s:%d/?directConnection=true&authSource=admin", host, port)
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri).SetAuth(options.Credential{Username: cfg.Username, Password: password, AuthSource: "admin"}))
		if err == nil {
			err = client.Database("admin").RunCommand(ctx, bson.D{{Key: "replSetGetStatus", Value: 1}}).Decode(&rsStatus)
		}
		if client != nil {
			_ = client.Disconnect(context.Background())
		}
		cancel()
		if err == nil {
			lastErr = nil
			result.CheckedHost = host
			break
		}
		lastErr = err
	}
	if lastErr != nil || rsStatus == nil {
		msg := "Connection failed"
		result.Status = "UNREACHABLE"
		result.Error = &msg
		result.DurationMS = time.Since(start).Milliseconds()
		log.Printf("MongoDB: UNREACHABLE — %v", lastErr)
		return result
	}

	members := bsonArrayMaps(rsStatus["members"])
	checkedHost := result.CheckedHost
	result = evaluateMongoReplicaSet(members, cfg.ExpectedNodes)
	result.CheckedHost = checkedHost
	result.DurationMS = time.Since(start).Milliseconds()
	log.Printf("MongoDB: %s", result.Status)
	return result
}

func evaluateMongoReplicaSet(members []map[string]any, expectedNodes int) Result {
	result := Result{Name: "MongoDB Replica Set", Status: "UNKNOWN", Details: []string{}}
	total := len(members)
	healthy := 0
	primary := "none"
	for _, m := range members {
		if IntValue(m["health"]) == 1 {
			healthy++
		}
		if StringValue(m["stateStr"]) == "PRIMARY" {
			primary = strings.Split(defaultString(StringValue(m["name"]), "?"), ":")[0]
		}
	}
	if healthy == total && primary != "none" && (expectedNodes == 0 || total >= expectedNodes) {
		result.Status = "HEALTHY"
	} else {
		result.Status = "DEGRADED"
	}
	result.Details = append(result.Details, fmt.Sprintf("Primary: %s  Members: %d/%d", primary, healthy, total))
	for _, m := range members {
		name := strings.Split(defaultString(StringValue(m["name"]), "?"), ":")[0]
		state := defaultString(StringValue(m["stateStr"]), "?")
		icon := "✗"
		if IntValue(m["health"]) == 1 {
			icon = "✓"
		}
		result.Details = append(result.Details, fmt.Sprintf("  %s %s: %s", icon, name, state))
	}
	result.Members = members
	return result
}
