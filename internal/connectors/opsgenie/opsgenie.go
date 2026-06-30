package opsgenie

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
		Name: "opsgenie", Description: "OpsGenie alerting and on-call", Icon: "📟",
		Tools: []tools.Tool{&alertsTool{}, &oncallTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.opsgenie.com/v2/alerts?limit=1", nil)
			req.Header.Set("Authorization", "GenieKey "+token)
			resp, _ := http.DefaultClient.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken func() string

func SetTokenProvider(fn func() string) { getToken = fn }

type alertsTool struct{}

func (t *alertsTool) Name() string        { return "opsgenie_alerts" }
func (t *alertsTool) Description() string { return "List OpsGenie alerts." }
func (t *alertsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *alertsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return ogAPI(ctx, "GET", "/v2/alerts?limit=20", nil)
}

type oncallTool struct{}

func (t *oncallTool) Name() string        { return "opsgenie_oncall" }
func (t *oncallTool) Description() string { return "Get current on-call schedules." }
func (t *oncallTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *oncallTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return ogAPI(ctx, "GET", "/v2/schedules?expand=oncall", nil)
}

func ogAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("OpsGenie not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.opsgenie.com"+path, body)
	req.Header.Set("Authorization", "GenieKey "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("opsgenie %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
