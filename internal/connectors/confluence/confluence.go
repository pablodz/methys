package confluence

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
	clientID := os.Getenv("ATLASSIAN_CLIENT_ID")
	clientSecret := os.Getenv("ATLASSIAN_CLIENT_SECRET")
	return &connectors.Connector{
		Name: "confluence", Description: "Confluence documentation and runbooks", Icon: "📚", AuthURL: "https://auth.atlassian.com/authorize", TokenURL: "https://auth.atlassian.com/oauth/token", ClientID: clientID, ClientSecret: clientSecret, Scopes: []string{"read:confluence-space.summary", "read:confluence-content.all"},
		Tools: []tools.Tool{&searchTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.atlassian.com/ex/confluence/"+getCloudID()+"/rest/api/content", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			resp, _ := http.DefaultClient.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken, getCloudID func() string

func SetTokenProvider(tk func() string)    { getToken = tk }
func SetCloudIDProvider(cid func() string) { getCloudID = cid }

type searchTool struct{}

func (t *searchTool) Name() string        { return "confluence_search" }
func (t *searchTool) Description() string { return "Search Confluence pages." }
func (t *searchTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"query": map[string]any{"type": "string"}}, "required": []string{"query"}}
}
func (t *searchTool) Run(ctx context.Context, args map[string]any) (string, error) {
	q, _ := args["query"].(string)
	return cfAPI(ctx, "GET", "/rest/api/content/search?cql=text~%22"+q+"%22&limit=10", nil)
}

func cfAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	cid := getCloudID()
	if token == "" || cid == "" {
		return "", fmt.Errorf("Confluence not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.atlassian.com/ex/confluence/"+cid+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("confluence %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
