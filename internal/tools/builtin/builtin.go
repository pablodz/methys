package builtin

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"methys/internal/tools"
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

type ExecTool struct{}

func (e *ExecTool) Name() string { return "exec_command" }
func (e *ExecTool) Description() string {
	return "Execute any shell command. Use this for system operations, docker management (start/stop/rm), package installs, file operations, and any task not covered by other tools. Returns stdout and stderr. Commands run via bash -c."
}
func (e *ExecTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{"type": "string", "description": "The shell command to execute"},
		},
		"required": []string{"command"},
	}
}
func (e *ExecTool) RequiresApproval() bool { return true }
func (e *ExecTool) Run(ctx context.Context, args map[string]any) (string, error) {
	cmdStr, _ := args["command"].(string)
	if cmdStr == "" {
		return "", fmt.Errorf("command is required")
	}

	cmd := exec.CommandContext(ctx, "bash", "-c", cmdStr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("exit: %d\n%s", cmd.ProcessState.ExitCode(), string(out)), nil
	}
	return string(out), nil
}

func (e *ExecTool) RunStreaming(ctx context.Context, args map[string]any, onOutput func(string)) (string, error) {
	cmdStr, _ := args["command"].(string)
	if cmdStr == "" {
		return "", fmt.Errorf("command is required")
	}

	cmd := exec.CommandContext(ctx, "bash", "-c", cmdStr)
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1", "TERM=dumb")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start: %w", err)
	}

	var fullOutput strings.Builder
	var mu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)

	copyLines := func(r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			line := scanner.Text() + "\n"
			mu.Lock()
			fullOutput.WriteString(line)
			mu.Unlock()
			onOutput(line)
		}
	}

	go copyLines(stdout)
	go copyLines(stderr)

	wg.Wait()
	err = cmd.Wait()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}

	result := fullOutput.String()
	if exitCode != 0 {
		result = fmt.Sprintf("exit: %d\n%s", exitCode, result)
	}
	return result, nil
}

type WebSearchTool struct{}

func (w *WebSearchTool) Name() string { return "web_search" }
func (w *WebSearchTool) Description() string {
	return "Search the web using DuckDuckGo. Returns top results."
}
func (w *WebSearchTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "Search query"},
		},
		"required": []string{"query"},
	}
}
func (w *WebSearchTool) Run(ctx context.Context, args map[string]any) (string, error) {
	query, _ := args["query"].(string)
	if query == "" {
		return "", fmt.Errorf("query is required")
	}

	url := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", strings.ReplaceAll(query, " ", "+"))
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Methys/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 50_000))

	return fmt.Sprintf("Web search results for: %s\n\n%s", query, extractText(string(body))), nil
}

func extractText(html string) string {
	var result strings.Builder
	inTag := false
	for _, c := range html {
		if c == '<' {
			inTag = true
			continue
		}
		if c == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(c)
		}
	}
	text := result.String()
	lines := strings.Split(text, "\n")
	var clean []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	if len(clean) > 30 {
		clean = clean[:30]
	}
	return strings.Join(clean, "\n")
}

func RegisterAll(r *tools.Registry) {
	r.Register(&HTTPTool{})
	r.Register(&ExecTool{})
	r.Register(&WebSearchTool{})
}
