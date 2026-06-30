package pagerduty

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"methys/internal/connectors"
	"methys/internal/tools"
	"net/http"
	"os"
	"time"
)

func New() *connectors.Connector {
	clientID := os.Getenv("PAGERDUTY_CLIENT_ID")
	clientSecret := os.Getenv("PAGERDUTY_CLIENT_SECRET")
	return &connectors.Connector{
		Name: "pagerduty", Description: "PagerDuty incident management and on-call", Icon: "📟", AuthURL: "https://identity.pagerduty.com/oauth/authorize", TokenURL: "https://identity.pagerduty.com/oauth/token", ClientID: clientID, ClientSecret: clientSecret, Scopes: []string{"incidents.read", "services.read"},
		Tools: []tools.Tool{&incidentsTool{}, &oncallsTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.pagerduty.com/incidents?limit=1", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Accept", "application/vnd.pagerduty+json;version=2")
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

type incidentsTool struct{}

func (t *incidentsTool) Name() string        { return "pagerduty_incidents" }
func (t *incidentsTool) Description() string { return "List PagerDuty incidents." }
func (t *incidentsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *incidentsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return pdAPI(ctx, "GET", "/incidents?limit=20", nil)
}

type oncallsTool struct{}

func (t *oncallsTool) Name() string        { return "pagerduty_oncalls" }
func (t *oncallsTool) Description() string { return "List current on-call users." }
func (t *oncallsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *oncallsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return pdAPI(ctx, "GET", "/oncalls", nil)
}

func pdAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("PagerDuty not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.pagerduty.com"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.pagerduty+json;version=2")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("pagerduty %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
