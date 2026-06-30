package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HTTPTool struct{}

func (h *HTTPTool) Name() string { return "http_request" }
func (h *HTTPTool) Description() string {
	return "Make an HTTP request to a URL. Returns the response body."
}
func (h *HTTPTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"url":    map[string]any{"type": "string", "description": "The URL to request"},
			"method": map[string]any{"type": "string", "description": "HTTP method (GET, POST, etc)", "default": "GET"},
		},
		"required": []string{"url"},
	}
}
func (h *HTTPTool) Run(ctx context.Context, args map[string]any) (string, error) {
	url, _ := args["url"].(string)
	method, _ := args["method"].(string)
	if method == "" {
		method = "GET"
	}

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 100_000))
	return fmt.Sprintf("Status: %d\n%s", resp.StatusCode, string(body)), nil
}

var _ Tool = (*HTTPTool)(nil)
