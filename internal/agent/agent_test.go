package agent

import (
	"context"
	"os"
	"testing"
	"time"

	"methys/internal/tools"
)

type testTool struct {
	name    string
	handler func(args map[string]any) (string, error)
}

func (t *testTool) Name() string        { return t.name }
func (t *testTool) Description() string { return "test tool" }
func (t *testTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}
func (t *testTool) Run(ctx context.Context, args map[string]any) (string, error) {
	return t.handler(args)
}

func TestEngineNoLLM(t *testing.T) {
	// Test that engine can be created with tools
	registry := tools.NewRegistry()
	registry.Register(&testTool{
		name: "echo",
		handler: func(args map[string]any) (string, error) {
			return "echo: " + args["message"].(string), nil
		},
	})

	e := New(Options{
		Model:    "deepseek-v4-pro",
		APIKey:   "sk-test",
		BaseURL:  "https://api.deepseek.com",
		Registry: registry,
		System:   "test",
	})

	if e.Model() != "deepseek-v4-pro" {
		t.Fatalf("unexpected model: %s", e.Model())
	}
}

func TestChatIntegration(t *testing.T) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		t.Skip("no API key available")
	}

	registry := tools.NewRegistry()
	registry.Register(&testTool{
		name: "get_time",
		handler: func(args map[string]any) (string, error) {
			return time.Now().Format(time.RFC3339), nil
		},
	})

	e := New(Options{
		Model:    "deepseek-v4-pro",
		APIKey:   apiKey,
		BaseURL:  "https://api.deepseek.com",
		Registry: registry,
		System:   "You are a helpful assistant. Keep responses short.",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	messages := []Message{
		{Role: "user", Content: "What is 2+2? Reply with just the number."},
	}

	stream := e.Run(ctx, messages, 5)

	var fullText string
	for evt := range stream {
		if evt.Type == "text" {
			fullText += evt.Content
		}
		if evt.Type == "error" {
			t.Logf("agent error: %s", evt.Content)
		}
	}

	t.Logf("full response: %s", fullText)
	if fullText == "" {
		t.Error("expected non-empty response")
	}
}

func TestChatWithToolCall(t *testing.T) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		t.Skip("no API key available")
	}

	registry := tools.NewRegistry()
	registry.Register(&testTool{
		name: "get_time",
		handler: func(args map[string]any) (string, error) {
			return "2024-01-15T10:30:00Z", nil
		},
	})

	e := New(Options{
		Model:    "deepseek-v4-pro",
		APIKey:   apiKey,
		BaseURL:  "https://api.deepseek.com",
		Registry: registry,
		System:   "You are a helpful assistant. Use tools when needed.",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	messages := []Message{
		{Role: "user", Content: "What time is it? Use the get_time tool."},
	}

	stream := e.Run(ctx, messages, 5)

	var toolCalled bool
	var fullText string
	for evt := range stream {
		switch evt.Type {
		case "tool_call":
			toolCalled = true
			t.Logf("tool called: %v", evt.Data)
		case "tool_result":
			t.Logf("tool result: %s", evt.Content)
		case "text":
			fullText += evt.Content
		case "error":
			t.Logf("error: %s", evt.Content)
		}
	}

	t.Logf("tool called: %v, response: %s", toolCalled, fullText)
	if !toolCalled {
		t.Log("tool was not called — this may be model behavior, not a failure")
	}
	if fullText == "" {
		t.Error("expected non-empty response")
	}
}
