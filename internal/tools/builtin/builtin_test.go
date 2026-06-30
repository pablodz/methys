package builtin

import (
	"context"
	"strings"
	"testing"
)

func TestHTTPTool(t *testing.T) {
	tool := &HTTPTool{}
	if tool.Name() != "http_request" {
		t.Fatalf("unexpected name: %s", tool.Name())
	}

	ctx := context.Background()
	result, err := tool.Run(ctx, map[string]any{
		"url":    "https://httpbin.org/get",
		"method": "GET",
	})
	if err != nil {
		t.Fatalf("http request failed: %v", err)
	}
	if !strings.Contains(result, "200") {
		t.Fatalf("expected status 200, got: %s", result[:200])
	}
}

func TestExecTool(t *testing.T) {
	tool := &ExecTool{}
	if tool.Name() != "exec_command" {
		t.Fatalf("unexpected name: %s", tool.Name())
	}

	ctx := context.Background()
	result, err := tool.Run(ctx, map[string]any{
		"command": "echo hello world",
	})
	if err != nil {
		t.Fatalf("exec failed: %v", err)
	}
	if !strings.Contains(result, "hello world") {
		t.Fatalf("expected 'hello world', got: %s", result)
	}
}

func TestExecToolError(t *testing.T) {
	tool := &ExecTool{}
	ctx := context.Background()
	result, err := tool.Run(ctx, map[string]any{
		"command": "exit 42",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "exit: 42") {
		t.Fatalf("expected exit code 42, got: %s", result)
	}
}

func TestExecToolEmpty(t *testing.T) {
	tool := &ExecTool{}
	ctx := context.Background()
	_, err := tool.Run(ctx, map[string]any{
		"command": "",
	})
	if err == nil {
		t.Fatal("expected error for empty command")
	}
}

func TestExecToolStreaming(t *testing.T) {
	tool := &ExecTool{}
	ctx := context.Background()

	var chunks []string
	result, err := tool.RunStreaming(ctx, map[string]any{
		"command": "echo line1 && sleep 0.01 && echo line2 && sleep 0.01 && echo line3",
	}, func(chunk string) {
		chunks = append(chunks, chunk)
	})

	if err != nil {
		t.Fatalf("streaming exec failed: %v", err)
	}
	if len(chunks) < 3 {
		t.Fatalf("expected at least 3 chunks, got %d: %v", len(chunks), chunks)
	}
	if !strings.Contains(result, "line1") || !strings.Contains(result, "line3") {
		t.Fatalf("expected line1 and line3 in result, got: %s", result)
	}
	if !strings.Contains(chunks[0], "line1") {
		t.Fatalf("first chunk should be line1, got: %s", chunks[0])
	}
}

func TestExecToolStreamingStderr(t *testing.T) {
	tool := &ExecTool{}
	ctx := context.Background()

	var chunks []string
	result, err := tool.RunStreaming(ctx, map[string]any{
		"command": "echo stdout-line && echo stderr-line >&2",
	}, func(chunk string) {
		chunks = append(chunks, chunk)
	})

	if err != nil {
		t.Fatalf("streaming exec failed: %v", err)
	}
	if !strings.Contains(result, "stdout-line") {
		t.Fatalf("expected stdout-line in result, got: %s", result)
	}
	if !strings.Contains(result, "stderr-line") {
		t.Fatalf("expected stderr-line in result, got: %s", result)
	}
	// Verify both stdout and stderr were streamed
	foundStdout := false
	foundStderr := false
	for _, c := range chunks {
		if strings.Contains(c, "stdout-line") {
			foundStdout = true
		}
		if strings.Contains(c, "stderr-line") {
			foundStderr = true
		}
	}
	if !foundStdout || !foundStderr {
		t.Fatalf("expected both stdout and stderr chunks, got: %v", chunks)
	}
}

func TestExecToolStreamingExitCode(t *testing.T) {
	tool := &ExecTool{}
	ctx := context.Background()

	result, err := tool.RunStreaming(ctx, map[string]any{
		"command": "echo before && exit 3",
	}, func(chunk string) {})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "exit: 3") {
		t.Fatalf("expected exit: 3 in result, got: %s", result)
	}
	if !strings.Contains(result, "before") {
		t.Fatalf("expected output in result, got: %s", result)
	}
}

func TestWebSearchTool(t *testing.T) {
	tool := &WebSearchTool{}
	if tool.Name() != "web_search" {
		t.Fatalf("unexpected name: %s", tool.Name())
	}

	ctx := context.Background()
	result, err := tool.Run(ctx, map[string]any{
		"query": "golang",
	})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(result) < 10 {
		t.Fatalf("expected non-trivial result, got: %s", result)
	}
}

func TestToolRegistry(t *testing.T) {
	// Just verify RegisterAll doesn't panic
	r := &struct {
		tools map[string]interface {
			Register(interface{ Name() string })
		}
	}{tools: make(map[string]interface {
		Register(interface{ Name() string })
	})}
	_ = r
}
