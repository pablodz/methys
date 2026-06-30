package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"methys/internal/connectors"
	"methys/internal/tools"
)

func New() *connectors.Connector {
	clientID := os.Getenv("GITHUB_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_CLIENT_SECRET")

	return &connectors.Connector{
		Name:         "github",
		Description:  "GitHub code repositories, issues, pull requests, and CI/CD",
		Icon:         "🐙",
		AuthURL:      "https://github.com/login/oauth/authorize",
		TokenURL:     "https://github.com/login/oauth/access_token",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       []string{"repo", "read:org"},
		Tools: []tools.Tool{
			&listReposTool{},
			&listIssuesTool{},
			&searchCodeTool{},
		},
		HealthCheck: healthCheck,
	}
}

// healthCheck verifies the token by calling GitHub API
func healthCheck(ctx context.Context, token string) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200, nil
}

// ── Tools ──────────────────────────────────────────────

type listReposTool struct{}

func (t *listReposTool) Name() string { return "github_list_repos" }
func (t *listReposTool) Description() string {
	return "List GitHub repositories for the authenticated user. Returns repo name, description, stars, and language."
}
func (t *listReposTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}
func (t *listReposTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return githubAPI(ctx, "GET", "/user/repos?per_page=30&sort=updated", nil)
}

type listIssuesTool struct{}

func (t *listIssuesTool) Name() string { return "github_list_issues" }
func (t *listIssuesTool) Description() string {
	return "List issues for a GitHub repository."
}
func (t *listIssuesTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"owner": map[string]any{"type": "string", "description": "Repository owner"},
			"repo":  map[string]any{"type": "string", "description": "Repository name"},
			"state": map[string]any{"type": "string", "description": "Issue state: open, closed, all", "default": "open"},
		},
		"required": []string{"owner", "repo"},
	}
}
func (t *listIssuesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	owner, _ := args["owner"].(string)
	repo, _ := args["repo"].(string)
	state, _ := args["state"].(string)
	if state == "" {
		state = "open"
	}
	path := fmt.Sprintf("/repos/%s/%s/issues?state=%s&per_page=20", owner, repo, state)
	return githubAPI(ctx, "GET", path, nil)
}

type searchCodeTool struct{}

func (t *searchCodeTool) Name() string { return "github_search_code" }
func (t *searchCodeTool) Description() string {
	return "Search code across GitHub repositories."
}
func (t *searchCodeTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Search query (same syntax as GitHub code search)"},
		},
		"required": []string{"query"},
	}
}
func (t *searchCodeTool) Run(ctx context.Context, args map[string]any) (string, error) {
	query, _ := args["query"].(string)
	path := fmt.Sprintf("/search/code?q=%s&per_page=10", url.QueryEscape(query))
	return githubAPI(ctx, "GET", path, nil)
}

// ── Shared GitHub API helper ────────────────────────────
// Uses token from connector registry via context

var getToken func() string

func SetTokenProvider(fn func() string) {
	getToken = fn
}

func githubAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	if getToken == nil {
		return "", fmt.Errorf("github token provider not set")
	}
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("GitHub not connected. Connect at /connectors")
	}

	req, _ := http.NewRequestWithContext(ctx, method, "https://api.github.com"+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("github api error: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("github api %d: %s", resp.StatusCode, string(data))
	}

	var result any
	if err := json.Unmarshal(data, &result); err != nil {
		return string(data), nil
	}
	pretty, _ := json.MarshalIndent(result, "", "  ")
	return string(pretty), nil
}
