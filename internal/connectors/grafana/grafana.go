package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"methys/internal/connectors"
	"methys/internal/tools"
)

func New() *connectors.Connector {
	return &connectors.Connector{
		Name:        "grafana",
		Description: "Grafana dashboards, alerts, and data sources",
		Icon:        "📊",
		AuthURL:     "",
		TokenURL:    "",
		Tools: []tools.Tool{
			&searchDashboardsTool{},
			&queryPrometheusTool{},
			&listAlertsTool{},
		},
		HealthCheck: healthCheck,
	}
}

var getToken func() string

func SetTokenProvider(fn func() string) { getToken = fn }

func healthCheck(ctx context.Context, token string) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", os.Getenv("GRAFANA_URL")+"/api/org", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200, nil
}

type searchDashboardsTool struct{}

func (t *searchDashboardsTool) Name() string        { return "grafana_search_dashboards" }
func (t *searchDashboardsTool) Description() string { return "Search Grafana dashboards by query." }
func (t *searchDashboardsTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Search query"},
		},
	}
}
func (t *searchDashboardsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	return grafanaAPI(ctx, "GET", "/api/search?query="+q, nil)
}

type queryPrometheusTool struct{}

func (t *queryPrometheusTool) Name() string        { return "grafana_query_prometheus" }
func (t *queryPrometheusTool) Description() string { return "Query Prometheus metrics via Grafana." }
func (t *queryPrometheusTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"datasource_id": map[string]any{"type": "string", "description": "Prometheus datasource UID"},
			"query":         map[string]any{"type": "string", "description": "PromQL query"},
		},
		"required": []string{"datasource_id", "query"},
	}
}
func (t *queryPrometheusTool) Run(ctx context.Context, args map[string]any) (string, error) {
	ds, _ := args["datasource_id"].(string)
	q, _ := args["query"].(string)
	return grafanaAPI(ctx, "GET", fmt.Sprintf("/api/datasources/proxy/uid/%s/api/v1/query?query=%s", ds, q), nil)
}

type listAlertsTool struct{}

func (t *listAlertsTool) Name() string        { return "grafana_list_alerts" }
func (t *listAlertsTool) Description() string { return "List Grafana alert rules and their state." }
func (t *listAlertsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *listAlertsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return grafanaAPI(ctx, "GET", "/api/v1/ngalert/alerts", nil)
}

func grafanaAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	baseURL := os.Getenv("GRAFANA_URL")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Grafana not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, baseURL+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("grafana %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
