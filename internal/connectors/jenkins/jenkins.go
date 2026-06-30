package jenkins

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
		Name: "jenkins", Description: "Jenkins CI/CD pipeline execution", Icon: "🔧",
		Tools: []tools.Tool{&jobsTool{}, &buildsTool{}}, HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", getBase()+"/api/json", nil)
			req.SetBasicAuth(getUser(), token)
			resp, _ := http.DefaultClient.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken, getBase, getUser func() string

func SetTokenProvider(tk func() string) { getToken = tk }
func SetBaseProvider(b func() string)   { getBase = b }
func SetUserProvider(u func() string)   { getUser = u }

type jobsTool struct{}

func (t *jobsTool) Name() string        { return "jenkins_jobs" }
func (t *jobsTool) Description() string { return "List Jenkins jobs." }
func (t *jobsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *jobsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return jkAPI(ctx, "GET", "/api/json", nil)
}

type buildsTool struct{}

func (t *buildsTool) Name() string        { return "jenkins_builds" }
func (t *buildsTool) Description() string { return "Get Jenkins job builds." }
func (t *buildsTool) Parameters() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{"job": map[string]any{"type": "string"}}, "required": []string{"job"}}
}
func (t *buildsTool) Run(ctx context.Context, args map[string]any) (string, error) {
	job, _ := args["job"].(string)
	return jkAPI(ctx, "GET", "/job/"+job+"/api/json", nil)
}

func jkAPI(ctx context.Context, method, path string, body io.Reader) (string, error) {
	base := getBase()
	user := getUser()
	token := getToken()
	if base == "" || token == "" {
		return "", fmt.Errorf("Jenkins not connected")
	}
	req, _ := http.NewRequestWithContext(ctx, method, base+path, body)
	req.SetBasicAuth(user, token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("jenkins %d: %s", resp.StatusCode, string(data))
	}
	var v any
	json.Unmarshal(data, &v)
	pretty, _ := json.MarshalIndent(v, "", "  ")
	return string(pretty), nil
}
