## Step 1: Initialize Go Module

**File Created:** go.mod

**Purpose:**
Initialize Go module with dependencies for HTTP server and Prometheus metrics.

**What was implemented:**

* Module name: github.com/shadowdeploy/shadowdeploy
* Go version: 1.21
* Added prometheus/client_golang dependency

---

## Step 2: Create Demo HTTP Service

**File Created:** app/main.go

**Purpose:**
Simple Go HTTP server for the demo application with Prometheus metrics.

**What was implemented:**

* HTTP endpoints: "/" (version info), "/health", "/metrics"
* Prometheus counters for requests and histogram for latency
* APP_VERSION and APP_ROLE environment variables support
* Random latency (50-250ms) and 5% error rate simulation

---

## Step 3: Create Application Dockerfile

**File Created:** app/Dockerfile

**Purpose:**
Multi-stage Docker build for the Go application.

**What was implemented:**

* Multi-stage build: golang:1.21-alpine (builder) -> alpine:3.19 (runtime)
* CGO_ENABLED=0 for static binary
* Small final image (~15MB)
* Exposes port 8080

---

## Step 4: Create Kubernetes Namespace

**File Created:** k8s/namespace.yaml

**Purpose:**
Define the project namespace for Kubernetes resources.

**What was implemented:**

* Namespace name: shadowdeploy

---

## Step 5: Create Stable Deployment

**File Created:** k8s/deployment-stable.yaml

**Purpose:**
Define the stable version deployment with 2 replicas.

**What was implemented:**

* Deployment name: app-stable
* Labels: app=shadowdeploy, role=stable
* 2 replicas with resource limits
* Environment: APP_VERSION=stable, APP_ROLE=stable

---

## Step 6: Create Candidate Deployment

**File Created:** k8s/deployment-candidate.yaml

**Purpose:**
Define the candidate version deployment with 1 replica.

**What was implemented:**

* Deployment name: app-candidate
* Labels: app=shadowdeploy, role=candidate
* 1 replica with resource limits
* Environment: APP_VERSION=candidate, APP_ROLE=candidate

---

## Step 7: Create Service

**File Created:** k8s/service.yaml

**Purpose:**
Expose the application via ClusterIP service.

**What was implemented:**

* Service name: shadowdeploy-service
* Type: ClusterIP
* Port: 80 → targetPort: 8080
* Selector: app=shadowdeploy (matches both stable and candidate)

---

## Step 8: Create Prometheus ConfigMap

**File Created:** k8s/prometheus/prometheus-config.yaml

**Purpose:**
Configure Prometheus to scrape the application metrics.

**What was implemented:**

* ConfigMap with prometheus.yml
* scrape_interval: 5s
* Target: shadowdeploy-service:80

---

## Step 9: Create Prometheus Deployment

**File Created:** k8s/prometheus/deployment.yaml

**Purpose:**
Deploy Prometheus in the cluster for metrics collection.

**What was implemented:**

* Deployment name: prometheus
* Image: prom/prometheus:latest
* Mount config from ConfigMap
* Port: 9090
* Resource limits set

---

## Step 10: Create Prometheus Service

**File Created:** k8s/prometheus/service.yaml

**Purpose:**
Expose Prometheus UI via ClusterIP service.

**What was implemented:**

* Service name: prometheus-service
* Type: ClusterIP
* Port: 9090

---

## Step 11: Create Chaos Mesh NetworkChaos Experiment

**File Created:** k8s/chaos/network-chaos.yaml

**Purpose:**
Inject network latency into candidate pods for chaos testing.

**What was implemented:**

* NetworkChaos with delay action
* Target: role=candidate in shadowdeploy namespace
* Latency: 100ms + 50ms jitter
* Duration: 60s

---

## Step 12: Create Prometheus Client

**File Created:** internal/monitor/prometheus.go

**Purpose:**
HTTP client to query Prometheus API for metrics.

**What was implemented:**

* PrometheusClient struct with Query method
* Queries /api/v1/query endpoint
* Parses JSON response and returns float64 value

---

## Step 13: Create Metric Checker

**File Created:** internal/monitor/checker.go

**Purpose:**
Evaluate Prometheus metrics against defined thresholds.

**What was implemented:**

* CheckCandidate function
* Queries latency and error rate for candidate role
* Returns CheckResult with violation status and message

---

## Step 14: Create Rollback Executor

**File Created:** internal/rollback/executor.go

**Purpose:**
Execute Kubernetes rollback by scaling candidate to zero.

**What was implemented:**

* Execute function - runs kubectl scale command
* IsRolledBack function - checks if rollback completed

---

## Step 15: Create Watcher Main Entry Point

**File Created:** cmd/watcher/main.go

**Purpose:**
Main loop that monitors metrics and triggers rollback on violation.

**What was implemented:**

* Polls Prometheus every 10 seconds
* Logs latency and error rate
* Calls rollback.Execute() on threshold violation

---

## Step 16: Create Watcher Configuration

**File Created:** config/watcher-config.yaml

**Purpose:**
Store watcher configuration including thresholds and endpoints.

**What was implemented:**

* Prometheus URL and poll interval
* Max latency: 500ms, max error rate: 5%
* Namespace and rollback target deployment

---

## Step 17: Create Argo CD Application Manifest

**File Created:** config/argo/application.yaml

**Purpose:**
Define Argo CD Application to sync Kubernetes manifests from Git.

**What was implemented:**

* Application name: shadowdeploy-app
* Syncs k8s/ directory to shadowdeploy namespace
* Automated sync with prune and self-heal enabled

---