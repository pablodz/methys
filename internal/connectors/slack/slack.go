package slack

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
	clientID := os.Getenv("SLACK_CLIENT_ID")
	clientSecret := os.Getenv("SLACK_CLIENT_SECRET")
	return &connectors.Connector{
		Name: "slack", Description: "Slack messaging and channel history", Icon: "💬",
		AuthURL: "https://slack.com/oauth/v2/authorize", TokenURL: "https://slack.com/api/oauth.v2.access",
		ClientID: clientID, ClientSecret: clientSecret, Scopes: []string{"channels:history", "channels:read", "users:read"},
		Tools: []tools.Tool{&channelsTool{}, &historyTool{}},
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://slack.com/api/auth.test", nil)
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

type channelsTool struct{}

func (t *channelsTool) Name() string        { return "slack_channels" }
func (t *channelsTool) Description() string { return "List Slack channels." }
func (t *channelsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *channelsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return slackAPI(ctx, "conversations.list?limit=50")
}

type historyTool struct{}

func (t *historyTool) Name() string        { return "slack_history" }
func (t *historyTool) Description() string { return "Get channel message history." }
func (t *historyTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"channel": map[string]any{"type": "string"}}, "required": []string{"channel"}}
}
func (t *historyTool) Run(ctx context.Context, args map[string]any) (string, error) {
	ch, _ := args["channel"].(string)
	return slackAPI(ctx, "conversations.history?channel="+ch+"&limit=20")
}

func slackAPI(ctx context.Context, methodPath string) (string, error) {
	token := getToken()
	if token == "" {
		return "", fmt.Errorf("Slack not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://slack.com/api/"+methodPath, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
