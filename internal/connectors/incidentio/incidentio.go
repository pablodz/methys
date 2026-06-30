package incidentio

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
		Name: "incident-io", Description: "incident.io incident management", Icon: "🚨",
		Tools: []tools.Tool{&incidentsTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.incident.io/v2/incidents?page_size=1", nil)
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

type incidentsTool struct{}

func (t *incidentsTool) Name() string        { return "incidentio_incidents" }
func (t *incidentsTool) Description() string { return "List incident.io incidents." }
func (t *incidentsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *incidentsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return ioAPI(ctx, "GET", "/v2/incidents?page_size=20", nil)
}

func ioAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("incident.io not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.incident.io"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("incidentio %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
