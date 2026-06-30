package dynatrace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"methys/internal/connectors"
	"methys/internal/tools"
)

func New() *connectors.Connector {
	return &connectors.Connector{
		Name: "dynatrace", Description: "Dynatrace observability and AIOps", Icon: "🟪",
		Tools: []tools.Tool{&problemsTool{}, &entitiesTool{}, &metricsTool{}},
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+getEnv()+"/api/v2/problems?pageSize=1", nil)
			req.Header.Set("Authorization", "Api-Token "+token)
			resp, _ := http.DefaultClient.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken, getEnv func() string

func SetTokenProvider(tk func() string) { getToken = tk }
func SetEnvProvider(env func() string)  { getEnv = env }

type problemsTool struct{}

func (t *problemsTool) Name() string        { return "dynatrace_problems" }
func (t *problemsTool) Description() string { return "List active Dynatrace problems." }
func (t *problemsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *problemsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return dtAPI(ctx, "GET", "/api/v2/problems?pageSize=20", nil)
}

type entitiesTool struct{}

func (t *entitiesTool) Name() string        { return "dynatrace_entities" }
func (t *entitiesTool) Description() string { return "List Dynatrace monitored entities." }
func (t *entitiesTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"type": map[string]any{"type": "string", "description": "Entity type (HOST, SERVICE, etc.)"},
		},
	}
}
func (t *entitiesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	et, _ := args["type"].(string)
	path := "/api/v2/entities?pageSize=20"
	if et != "" {
		path += "&entitySelector=type(" + et + ")"
	}
	return dtAPI(ctx, "GET", path, nil)
}

type metricsTool struct{}

func (t *metricsTool) Name() string        { return "dynatrace_metrics" }
func (t *metricsTool) Description() string { return "Query Dynatrace metrics." }
func (t *metricsTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Metric selector query"},
		},
		"required": []string{"query"},
	}
}
func (t *metricsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	return dtAPI(ctx, "GET", "/api/v2/metrics/query?metricSelector="+q, nil)
}

func dtAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Dynatrace not connected")
	}
	env := getEnv()
	if env == "" {
		env = "abc12345.live.dynatrace.com"
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://"+env+path, body)
	req.Header.Set("Authorization", "Api-Token "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("dynatrace %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
