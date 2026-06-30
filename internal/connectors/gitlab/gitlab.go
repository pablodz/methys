package gitlab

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
		Name: "gitlab", Description: "GitLab repositories and CI/CD", Icon: "🦊",
		Tools: []tools.Tool{&projectsTool{}, &issuesTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://gitlab.com/api/v4/user", nil)
			req.Header.Set("PRIVATE-TOKEN", token)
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

type projectsTool struct{}

func (t *projectsTool) Name() string        { return "gitlab_projects" }
func (t *projectsTool) Description() string { return "List GitLab projects." }
func (t *projectsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *projectsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return glAPI(ctx, "GET", "/api/v4/projects?membership=true&per_page=20", nil)
}

type issuesTool struct{}

func (t *issuesTool) Name() string        { return "gitlab_issues" }
func (t *issuesTool) Description() string { return "List GitLab project issues." }
func (t *issuesTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"project_id": map[string]any{"type": "string"}}, "required": []string{"project_id"}}
}
func (t *issuesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	pid, _ := args["project_id"].(string)
	return glAPI(ctx, "GET", "/api/v4/projects/"+pid+"/issues?per_page=20", nil)
}

func glAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("GitLab not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://gitlab.com"+path, body)
	req.Header.Set("PRIVATE-TOKEN", token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("gitlab %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
