package monitor

type Thresholds struct {
	MaxLatency    float64
	MaxErrorRate  float64
	Namespace     string
	PrometheusURL string
}

type CheckResult struct {
	Latency   float64
	ErrorRate float64
	Violated  bool
	Message   string
}

func CheckCandidate(client *PrometheusClient, t Thresholds) CheckResult {
	latencyQuery := `avg(rate(app_request_duration_seconds_bucket{role="candidate"}[5m])) * 1000`
	errorQuery := `sum(rate(app_requests_total{role="candidate",status="500"}[5m])) / sum(rate(app_requests_total{role="candidate"}[5m])) * 100`

	latency, errLat := client.Query(latencyQuery)
	errRate, errErr := client.Query(errorQuery)

	result := CheckResult{
		Violated: false,
	}

	if errLat == nil {
		result.Latency = latency
	} else {
		result.Latency = 0
	}

	if errErr == nil {
		result.ErrorRate = errRate
	} else {
		result.ErrorRate = 0
	}

	if result.Latency > t.MaxLatency {
		result.Violated = true
		result.Message = "Latency threshold exceeded"
	}

	if result.ErrorRate > t.MaxErrorRate {
		result.Violated = true
		result.Message = "Error rate threshold exceeded"
	}

	return result
}