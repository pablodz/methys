package bitbucket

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
	clientID := os.Getenv("BITBUCKET_CLIENT_ID")
	clientSecret := os.Getenv("BITBUCKET_CLIENT_SECRET")
	return &connectors.Connector{
		Name: "bitbucket", Description: "Bitbucket repositories and pipelines", Icon: "🔵", AuthURL: "https://bitbucket.org/site/oauth2/authorize", TokenURL: "https://bitbucket.org/site/oauth2/access_token", ClientID: clientID, ClientSecret: clientSecret, Scopes: []string{"repository", "pipeline"},
		Tools: []tools.Tool{&reposTool{}, &prsTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.bitbucket.org/2.0/user", nil)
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

type reposTool struct{}

func (t *reposTool) Name() string        { return "bitbucket_repos" }
func (t *reposTool) Description() string { return "List Bitbucket repositories." }
func (t *reposTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *reposTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return bbAPI(ctx, "GET", "/2.0/repositories?role=member&pagelen=20", nil)
}

type prsTool struct{}

func (t *prsTool) Name() string        { return "bitbucket_pullrequests" }
func (t *prsTool) Description() string { return "List pull requests for a repository." }
func (t *prsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"workspace": map[string]any{"type": "string"}, "repo": map[string]any{"type": "string"}}, "required": []string{"workspace", "repo"}}
}
func (t *prsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	ws, _ := args["workspace"].(string)
	repo, _ := args["repo"].(string)
	return bbAPI(ctx, "GET", "/2.0/repositories/"+ws+"/"+repo+"/pullrequests?pagelen=20", nil)
}

func bbAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Bitbucket not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.bitbucket.org"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("bitbucket %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
