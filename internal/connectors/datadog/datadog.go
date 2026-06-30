package datadog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"methys/internal/connectors"
	"methys/internal/tools"
)

func New() *connectors.Connector {
	clientID := os.Getenv("DATADOG_CLIENT_ID")
	clientSecret := os.Getenv("DATADOG_CLIENT_SECRET")

	return &connectors.Connector{
		Name:         "datadog",
		Description:  "Datadog monitoring, metrics, logs, and APM",
		Icon:         "🐶",
		AuthURL:      "https://app.datadoghq.com/oauth2/v1/authorize",
		TokenURL:     "https://api.datadoghq.com/oauth2/v1/token",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       []string{"api_keys_read", "metrics_read", "monitors_read", "logs_read"},
		Tools: []tools.Tool{
			&listMonitorsTool{},
			&queryMetricsTool{},
			&queryLogsTool{},
		},
		HealthCheck: healthCheck,
	}
}

func healthCheck(ctx context.Context, token string) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.datadoghq.com/api/v1/validate", nil)
	req.Header.Set("DD-API-KEY", token)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200, nil
}

var getToken func() string

func SetTokenProvider(fn func() string) {
	getToken = fn
}

// ── Tools ──────────────────────────────────────────────

type listMonitorsTool struct{}

func (t *listMonitorsTool) Name() string        { return "datadog_list_monitors" }
func (t *listMonitorsTool) Description() string { return "List Datadog monitors and their status." }
func (t *listMonitorsTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}
func (t *listMonitorsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return datadogAPI(ctx, "GET", "/api/v1/monitor", nil)
}

type queryMetricsTool struct{}

func (t *queryMetricsTool) Name() string { return "datadog_query_metrics" }
func (t *queryMetricsTool) Description() string {
	return "Query Datadog metrics. Use Datadog query syntax."
}
func (t *queryMetricsTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Datadog metrics query (e.g., 'avg:system.cpu.user{*}')"},
			"from":  map[string]any{"type": "string", "description": "Start time (Unix seconds)", "default": "3600"},
			"to":    map[string]any{"type": "string", "description": "End time (Unix seconds)", "default": "now"},
		},
		"required": []string{"query"},
	}
}
func (t *queryMetricsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	query, _ := args["query"].(string)
	from, _ := args["from"].(string)
	to, _ := args["to"].(string)
	path := fmt.Sprintf("/api/v1/query?from=%s&to=%s&query=%s", from, to, query)
	return datadogAPI(ctx, "GET", path, nil)
}

type queryLogsTool struct{}

func (t *queryLogsTool) Name() string        { return "datadog_query_logs" }
func (t *queryLogsTool) Description() string { return "Query Datadog logs." }
func (t *queryLogsTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Log search query"},
		},
		"required": []string{"query"},
	}
}
func (t *queryLogsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	query, _ := args["query"].(string)
	body := fmt.Sprintf(`{"query":"%s","limit":20}`, query)
	return datadogAPI(ctx, "POST", "/api/v2/logs/events/search", strings.NewReader(body))
}

func datadogAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	if getToken == nil {
		return "", fmt.Errorf("datadog token provider not set")
	}
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Datadog not connected. Connect at /connectors")
	}

	req, _ := http.NewRequestWithContext(ctx, method, "https://api.datadoghq.com"+path, body)
	req.Header.Set("DD-API-KEY", token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("datadog api error: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("datadog api %d: %s", resp.StatusCode, string(data))
	}

	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		return string(data), nil
	}
	pretty, _ := json.MarshalIndent(result, "", "  ")
	return string(pretty), nil
}
