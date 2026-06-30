package coroot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"methys/internal/connectors"
	"methys/internal/tools"
	"net/http"
	"time"
)

func New() *connectors.Connector {
	return &connectors.Connector{
		Name: "coroot", Description: "Coroot observability and root cause analysis", Icon: "🌳",
		Tools: []tools.Tool{&incidentsTool{}, &servicesTool{}, &metricsTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", getBase()+"/v1/projects", nil)
			req.Header.Set("Api-Key", token)
			resp, _ := http.DefaultClient.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken, getBase func() string

func SetTokenProvider(tk func() string) { getToken = tk }
func SetBaseProvider(b func() string)   { getBase = b }

type incidentsTool struct{}

func (t *incidentsTool) Name() string        { return "coroot_incidents" }
func (t *incidentsTool) Description() string { return "List Coroot incidents." }
func (t *incidentsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *incidentsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return ctAPI(ctx, "GET", "/v1/incidents", nil)
}

type servicesTool struct{}

func (t *servicesTool) Name() string        { return "coroot_services" }
func (t *servicesTool) Description() string { return "List Coroot services." }
func (t *servicesTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *servicesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return ctAPI(ctx, "GET", "/v1/projects", nil)
}

type metricsTool struct{}

func (t *metricsTool) Name() string        { return "coroot_metrics" }
func (t *metricsTool) Description() string { return "Query Coroot metrics." }
func (t *metricsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"query": map[string]any{"type": "string"}}, "required": []string{"query"}}
}
func (t *metricsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	return ctAPI(ctx, "GET", "/v1/metrics?query="+q, nil)
}

func ctAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	base := getBase()
	token := getToken()
	if base == "" || token == "" {
		return "", fmt.Errorf("Coroot not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, base+path, body)
	req.Header.Set("Api-Key", token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("coroot %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
