package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_requests_total",
			Help: "Total number of requests",
		},
		[]string{"endpoint", "status"},
	)

	requestLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_request_duration_seconds",
			Help:    "Request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"endpoint"},
	)
)

var version = "v1.0.0"

func init() {
	prometheus.MustRegister(requestCount)
	prometheus.MustRegister(requestLatency)
}

func main() {
	if v := os.Getenv("APP_VERSION"); v != "" {
		version = v
	}

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.Handle("/metrics", promhttp.Handler())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Starting ShadowDeploy app version %s on port %s\n", version, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		requestLatency.WithLabelValues("/").Observe(duration)
	}()

	if rand.Float32() < 0.1 {
		time.Sleep(time.Duration(50+rand.Intn(200)) * time.Millisecond)
	}

	status := "200"
	if rand.Float32() < 0.05 {
		status = "500"
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
	requestCount.WithLabelValues("/", status).Inc()

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(fmt.Sprintf("ShadowDeploy %s - Running as %s\n", version, getRole())))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func getRole() string {
	role := os.Getenv("APP_ROLE")
	if role == "" {
		return "candidate"
	}
	return role
}