package monitor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type PrometheusClient struct {
	baseURL string
	client  *http.Client
}

type QueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Value []interface{} `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func NewPrometheusClient(url string) *PrometheusClient {
	return &PrometheusClient{
		baseURL: url,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *PrometheusClient) Query(query string) (float64, error) {
	url := fmt.Sprintf("%s/api/v1/query?query=%s", p.baseURL, query)
	resp, err := p.client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("prometheus returned status %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result QueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, err
	}

	if len(result.Data.Result) == 0 {
		return 0, nil
	}

	value := result.Data.Result[0].Value[1]
	switch v := value.(type) {
	case float64:
		return v, nil
	case string:
		var f float64
		fmt.Sscanf(v, "%f", &f)
		return f, nil
	}
	return 0, nil
}

func (p *PrometheusClient) QueryRange(query string, start, end time.Time, step string) ([]float64, error) {
	return nil, nil
}