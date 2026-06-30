package thousandeyes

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
		Name: "thousandeyes", Description: "ThousandEyes network monitoring", Icon: "👁️",
		Tools: []tools.Tool{&testsTool{}, &alertsTool{}},
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.thousandeyes.com/v7/tests", nil)
			req.Header.Set("Authorization", "Bearer "+token)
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

type testsTool struct{}

func (t *testsTool) Name() string        { return "thousandeyes_tests" }
func (t *testsTool) Description() string { return "List ThousandEyes tests." }
func (t *testsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *testsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return teAPI(ctx, "GET", "/v7/tests", nil)
}

type alertsTool struct{}

func (t *alertsTool) Name() string        { return "thousandeyes_alerts" }
func (t *alertsTool) Description() string { return "List ThousandEyes alert rules." }
func (t *alertsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *alertsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return teAPI(ctx, "GET", "/v7/alerts", nil)
}

func teAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("ThousandEyes not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.thousandeyes.com"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("thousandeyes %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
