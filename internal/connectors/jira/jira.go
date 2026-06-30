package jira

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
	clientID := os.Getenv("JIRA_CLIENT_ID")
	clientSecret := os.Getenv("JIRA_CLIENT_SECRET")
	return &connectors.Connector{
		Name: "jira", Description: "Jira issue tracking", Icon: "🎫", AuthURL: "https://auth.atlassian.com/authorize", TokenURL: "https://auth.atlassian.com/oauth/token", ClientID: clientID, ClientSecret: clientSecret, Scopes: []string{"read:jira-work", "write:jira-work"},
		Tools: []tools.Tool{&searchTool{}, &getIssueTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.atlassian.com/ex/jira/"+getCloudID()+"/rest/api/2/myself", nil)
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

func (t *searchTool) Name() string        { return "jira_search" }
func (t *searchTool) Description() string { return "Search Jira issues with JQL." }
func (t *searchTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"jql": map[string]any{"type": "string"}}, "required": []string{"jql"}}
}
func (t *searchTool) Run(ctx context.Context, args map[string]any) (string, error) {
	jql, _ := args["jql"].(string)
	return jiraAPI(ctx, "GET", "/rest/api/2/search?jql="+jql+"&maxResults=20", nil)
}

type getIssueTool struct{}

func (t *getIssueTool) Name() string        { return "jira_get_issue" }
func (t *getIssueTool) Description() string { return "Get a Jira issue by key." }
func (t *getIssueTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"key": map[string]any{"type": "string"}}, "required": []string{"key"}}
}
func (t *getIssueTool) Run(ctx context.Context, args map[string]any) (string, error) {
	key, _ := args["key"].(string)
	return jiraAPI(ctx, "GET", "/rest/api/2/issue/"+key, nil)
}

func jiraAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	token := getToken()
	cid := getCloudID()
	if token == "" || cid == "" {
		return "", fmt.Errorf("Jira not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, "https://api.atlassian.com/ex/jira/"+cid+path, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("jira %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
