package splunk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"methys/internal/connectors"
	"methys/internal/tools"
	"net/http"
	"strings"
	"time"
)

func New() *connectors.Connector {
	return &connectors.Connector{
		Name: "splunk", Description: "Splunk log search and analytics", Icon: "🔎",
		Tools: []tools.Tool{&searchTool{}, &indexesTool{}},
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			base := getBase()
			if base == "" {
				base = "https://localhost:8089"
			}
			req, _ := http.NewRequestWithContext(ctx, "GET", base+"/services/search/jobs?count=1", nil)
			req.Header.Set("Authorization", "Bearer "+token)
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

type searchTool struct{}

func (t *searchTool) Name() string        { return "splunk_search" }
func (t *searchTool) Description() string { return "Search Splunk with SPL queries." }
func (t *searchTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"query": map[string]any{"type": "string"}}, "required": []string{"query"}}
}
func (t *searchTool) Run(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	return splunkAPI(ctx, "POST", "/services/search/jobs", strings.NewReader("search="+q))
}

type indexesTool struct{}

func (t *indexesTool) Name() string        { return "splunk_indexes" }
func (t *indexesTool) Description() string { return "List Splunk indexes." }
func (t *indexesTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *indexesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return splunkAPI(ctx, "GET", "/services/data/indexes", nil)
}

func splunkAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Splunk not connected")
	}
	base := getBase()
	if base == "" {
		base = "https://localhost:8089"
	}
	req, _ := http.NewRequestWithContext(ctx, method, base+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("splunk %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
