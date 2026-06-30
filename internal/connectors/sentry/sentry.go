package sentry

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
		Name: "sentry", Description: "Sentry error tracking and performance", Icon: "🔍",
		Tools: []tools.Tool{&issuesTool{}, &projectsTool{}},
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://sentry.io/api/0/projects/", nil)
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

type issuesTool struct{}

func (t *issuesTool) Name() string        { return "sentry_issues" }
func (t *issuesTool) Description() string { return "List Sentry issues." }
func (t *issuesTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *issuesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return sentryAPI(ctx, "GET", "/api/0/issues/?limit=20", nil)
}

type projectsTool struct{}

func (t *projectsTool) Name() string        { return "sentry_projects" }
func (t *projectsTool) Description() string { return "List Sentry projects." }
func (t *projectsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *projectsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return sentryAPI(ctx, "GET", "/api/0/projects/", nil)
}

func sentryAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Sentry not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://sentry.io"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("sentry %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
