package agent

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// SubAgent is a specialized agent with its own system prompt and tools
type SubAgent struct {
	Name         string
	Description  string
	SystemPrompt string
	Engine       *Engine
}

// SubAgentResult holds the result of a sub-agent investigation
type SubAgentResult struct {
	AgentName string
	Findings  string
	Error     string
}

// RunSubAgents runs multiple sub-agents in parallel and collects their findings
func RunSubAgents(ctx context.Context, agents []SubAgent, query string) []SubAgentResult {
	var wg sync.WaitGroup
	results := make([]SubAgentResult, len(agents))

	for i, sa := range agents {
		wg.Add(1)
		go func(idx int, agent SubAgent) {
			defer wg.Done()

			subEngine := agent.Engine

			messages := []Message{
				{Role: "user", Content: query},
			}

			stream := subEngine.Run(ctx, messages, 10)

			var output strings.Builder
			for evt := range stream {
				switch evt.Type {
				case "text":
					output.WriteString(evt.Content)
				case "error":
					results[idx] = SubAgentResult{
						AgentName: agent.Name,
						Error:     evt.Content,
					}
					return
				}
			}

			results[idx] = SubAgentResult{
				AgentName: agent.Name,
				Findings:  output.String(),
			}
		}(i, sa)
	}

	wg.Wait()
	return results
}

// FormatSubAgentResults formats sub-agent results for the main agent
func FormatSubAgentResults(results []SubAgentResult) string {
	var sb strings.Builder
	sb.WriteString("## Sub-Agent Investigation Results\n\n")

	for _, r := range results {
		sb.WriteString(fmt.Sprintf("### %s\n", r.AgentName))
		if r.Error != "" {
			sb.WriteString(fmt.Sprintf("Error: %s\n\n", r.Error))
		} else {
			sb.WriteString(r.Findings)
			sb.WriteString("\n\n")
		}
	}
	return sb.String()
}
