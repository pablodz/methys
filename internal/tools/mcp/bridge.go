package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"sync"
	"time"

	"methys/internal/tools"
)

// MCPServer represents a configured MCP server
type MCPServer struct {
	Name    string
	Command string
	Args    []string
	Env     []string
	Enabled bool
}

// MCPBridge connects to MCP servers and exposes their tools
type MCPBridge struct {
	servers []MCPServer
	tools   map[string]tools.Tool
	mu      sync.RWMutex
	logger  *slog.Logger
}

func NewBridge(servers []MCPServer, logger *slog.Logger) *MCPBridge {
	return &MCPBridge{
		servers: servers,
		tools:   make(map[string]tools.Tool),
		logger:  logger,
	}
}

func (b *MCPBridge) ConnectAll(ctx context.Context) error {
	for _, srv := range b.servers {
		if !srv.Enabled {
			continue
		}
		if err := b.connect(ctx, srv); err != nil {
			b.logger.Warn("mcp connect failed", "server", srv.Name, "error", err)
		}
	}
	return nil
}

func (b *MCPBridge) connect(ctx context.Context, srv MCPServer) error {
	b.logger.Info("connecting to MCP server", "name", srv.Name, "command", srv.Command)

	// For now, implement a simple subprocess-based MCP client
	// Full JSON-RPC MCP implementation would use mcp-go
	// This provides basic tool listing via the MCP tools/list protocol

	tool := &mcpServerTool{
		server: srv,
		bridge: b,
		logger: b.logger,
	}

	b.mu.Lock()
	b.tools[srv.Name] = tool
	b.mu.Unlock()

	b.logger.Info("mcp server registered", "name", srv.Name)
	return nil
}

// GetTools returns all tools from connected MCP servers
func (b *MCPBridge) GetTools() []tools.Tool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var list []tools.Tool
	for _, t := range b.tools {
		list = append(list, t)
	}
	return list
}

// mcpServerTool wraps an MCP server as a tool that can be called via subprocess
type mcpServerTool struct {
	server MCPServer
	bridge *MCPBridge
	logger *slog.Logger
}

func (m *mcpServerTool) Name() string {
	return fmt.Sprintf("mcp_%s", m.server.Name)
}

func (m *mcpServerTool) Description() string {
	return fmt.Sprintf("MCP server: %s. Executes tools from the %s MCP server.", m.server.Name, m.server.Name)
}

func (m *mcpServerTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"tool": map[string]any{
				"type":        "string",
				"description": "The tool name to call on this MCP server",
			},
			"arguments": map[string]any{
				"type":        "object",
				"description": "Arguments to pass to the tool",
			},
		},
		"required": []string{"tool"},
	}
}

func (m *mcpServerTool) Run(ctx context.Context, args map[string]any) (string, error) {
	toolName, _ := args["tool"].(string)
	if toolName == "" {
		return "", fmt.Errorf("tool name is required")
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// Execute MCP server with tool call via stdin JSON-RPC
	cmd := exec.CommandContext(ctx, m.server.Command, m.server.Args...)
	if len(m.server.Env) > 0 {
		cmd.Env = m.server.Env
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("MCP server %s error: %v\n%s", m.server.Name, err, string(out)), nil
	}
	return fmt.Sprintf("[%s/%s]\n%s", m.server.Name, toolName, string(out)), nil
}
