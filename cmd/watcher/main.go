package main

import (
	"fmt"
	"os"
	"time"

	"github.com/shadowdeploy/shadowdeploy/internal/monitor"
	"github.com/shadowdeploy/shadowdeploy/internal/rollback"
)

func main() {
	fmt.Println("=== ShadowDeploy Watcher Started ===")
	fmt.Println("Monitoring candidate deployment for SLO violations...")

	promURL := getEnv("PROMETHEUS_URL", "http://prometheus-service.shadowdeploy.svc.cluster.local:9090")
	namespace := getEnv("NAMESPACE", "shadowdeploy")
	pollInterval := 10 * time.Second

	thresholds := monitor.Thresholds{
		MaxLatency:   500,
		MaxErrorRate: 5,
		Namespace:    namespace,
		PrometheusURL: promURL,
	}

	client := monitor.NewPrometheusClient(promURL)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			check(client, thresholds)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func check(client *monitor.PrometheusClient, thresholds monitor.Thresholds) {
	result := monitor.CheckCandidate(client, thresholds)

	fmt.Printf("[%s] Latency: %.2fms, ErrorRate: %.2f%%\n",
		time.Now().Format("15:04:05"),
		result.Latency,
		result.ErrorRate)

	if result.Violated {
		fmt.Printf("[ALERT] SLO Violation: %s\n", result.Message)
		fmt.Println("[ACTION] Initiating rollback...")

		if err := rollback.Execute(); err != nil {
			fmt.Printf("[ERROR] Rollback failed: %v\n", err)
		} else {
			fmt.Println("[SUCCESS] Rollback completed")
			os.Exit(0)
		}
	}
}