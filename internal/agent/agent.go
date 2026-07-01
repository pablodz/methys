package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pablodz/methys/internal/tools"
)

const maxToolOutputSize = 20_000 // max chars sent inline to the LLM; larger outputs are saved to a temp file

// truncateOutput saves large outputs to a temp file so the LLM can explore them
// with tools like jq, head, tail, wc, grep instead of bloating context.
func truncateOutput(s string) string {
	if len(s) <= maxToolOutputSize {
		return s
	}

	lines := strings.Count(s, "\n")
	size := humanNumber(len(s))
	dir, err := os.MkdirTemp("", "methys-out-*")
	if err != nil {
		return fmt.Sprintf("[error creating temp dir: %v]\n%s", err, s[:maxToolOutputSize])
	}
	fname := filepath.Join(dir, "output.txt")
	if err := os.WriteFile(fname, []byte(s), 0644); err != nil {
		return fmt.Sprintf("[error saving output: %v]\n%s", err, s[:maxToolOutputSize])
	}

	return fmt.Sprintf(`[Output: %s bytes, %s lines — saved to %s]

Use exec_command with tools like these to explore:
  wc -l < %[2]s           # line count
  head -n 50 < %[2]s      # first 50 lines
  tail -n 50 < %[2]s      # last 50 lines
  jq '.[0:5]' < %[2]s     # first 5 JSON items
  jq 'length' < %[2]s     # array length
  jq '.[] | select(...)' < %[2]s  # filter
  grep 'pattern' < %[2]s   # search
  python3 -c "..." < %[2]s # custom analysis

Full output is available as a temp file on disk. Use targeted commands to extract only what you need.`,
		size, lines, fname, fname, fname, fname, fname, fname, fname, fname)
}

func humanNumber(n int) string {
	s := strconv.Itoa(n)
	if n >= 1000 {
		return s[:len(s)-3] + "," + s[len(s)-3:]
	}
	return s
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

type ToolCall struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type LLMRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Tools       []any     `json:"tools,omitempty"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature,omitempty"`
}

type LLMChunk struct {
	Choices []struct {
		Delta struct {
			Content   string     `json:"content,omitempty"`
			ToolCalls []ToolCall `json:"tool_calls,omitempty"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason,omitempty"`
	} `json:"choices"`
}

type LLMResponse struct {
	Choices []struct {
		Message struct {
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

type ToolCallChunk struct {
	Index    int    `json:"index"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function,omitempty"`
}

type Engine struct {
	apiKey        string
	baseURL       string
	model         string
	registry      *tools.Registry
	system        string
	client        *http.Client
	logger        *slog.Logger
	approvalChans map[string]chan bool
	execMgr       *tools.ExecutionManager
	mu            sync.Mutex
}

type Options struct {
	APIKey   string
	BaseURL  string
	Model    string
	Registry *tools.Registry
	System   string
	Logger   *slog.Logger
}

func New(opts Options) *Engine {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Engine{
		apiKey:        opts.APIKey,
		baseURL:       strings.TrimRight(opts.BaseURL, "/"),
		model:         opts.Model,
		registry:      opts.Registry,
		system:        opts.System,
		logger:        opts.Logger,
		approvalChans: make(map[string]chan bool),
		execMgr:       tools.NewExecutionManager(),
		client:        &http.Client{Timeout: 5 * time.Minute},
	}
}

func (e *Engine) ExecMgr() *tools.ExecutionManager {
	return e.execMgr
}

func (e *Engine) Model() string { return e.model }

func (e *Engine) ResolveApproval(toolCallID string, approved bool) {
	e.mu.Lock()
	ch, ok := e.approvalChans[toolCallID]
	if ok {
		delete(e.approvalChans, toolCallID)
	}
	e.mu.Unlock()
	if ok {
		ch <- approved
	}
}

func (e *Engine) StopTool(toolCallID string) {
	e.execMgr.Stop(toolCallID)
}

func (e *Engine) StopAllTools() {
	e.execMgr.CancelOther("")
}

type StreamEvent struct {
	Type       string `json:"type"` // "text", "tool_call", "tool_result", "tool_output", "approval_required", "done", "error", "interrupted"
	Content    string `json:"content,omitempty"`
	Tool       string `json:"tool,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
	Data       any    `json:"data,omitempty"`
}

func (e *Engine) Run(ctx context.Context, messages []Message, maxRounds int) <-chan StreamEvent {
	out := make(chan StreamEvent, 64)

	go func() {
		defer close(out)

		conversation := make([]Message, 0, len(messages)+20)
		if e.system != "" {
			conversation = append(conversation, Message{Role: "system", Content: e.system})
		}
		conversation = append(conversation, sanitizeMessages(messages)...)

		for round := 0; round < maxRounds; round++ {
			select {
			case <-ctx.Done():
				out <- StreamEvent{Type: "interrupted"}
				return
			default:
			}

			conversation = sanitizeMessages(conversation)
			toolDefs := e.buildToolDefs()
			req := LLMRequest{
				Model:       e.model,
				Messages:    conversation,
				Tools:       toolDefs,
				Stream:      true,
				Temperature: 0.4,
			}

			chunks, err := e.streamChat(ctx, req)
			if err != nil {
				out <- StreamEvent{Type: "error", Content: err.Error()}
				return
			}

			var fullContent strings.Builder
			var toolCalls []ToolCall
			toolCallAcc := make(map[int]*ToolCall)

			for chunk := range chunks {
				if len(chunk.Choices) > 0 {
					delta := chunk.Choices[0].Delta
					if delta.Content != "" {
						fullContent.WriteString(delta.Content)
						out <- StreamEvent{Type: "text", Content: delta.Content}
					}
					if delta.ToolCalls != nil {
						for _, tc := range delta.ToolCalls {
							idx := tc.Index
							if existing, ok := toolCallAcc[idx]; ok {
								existing.Function.Arguments += tc.Function.Arguments
								if tc.ID != "" {
									existing.ID = tc.ID
								}
							} else {
								acc := &ToolCall{
									Index: idx,
									ID:    tc.ID,
									Type:  tc.Type,
								}
								acc.Function.Name = tc.Function.Name
								acc.Function.Arguments = tc.Function.Arguments
								toolCallAcc[idx] = acc
							}
						}
					}
				}
			}

			select {
			case <-ctx.Done():
				out <- StreamEvent{Type: "interrupted"}
				return
			default:
			}

			for i := 0; i < len(toolCallAcc); i++ {
				if tc, ok := toolCallAcc[i]; ok && tc.Function.Name != "" {
					toolCalls = append(toolCalls, *tc)
				}
			}

			if len(toolCalls) > 0 {
				assistantMsg := Message{Role: "assistant", ToolCalls: toolCalls}
				conversation = append(conversation, assistantMsg)
				out <- StreamEvent{Type: "tool_call", Data: toolCalls}

				for _, tc := range toolCalls {
					toolName := tc.Function.Name
					var args map[string]any
					json.Unmarshal([]byte(tc.Function.Arguments), &args)

					select {
					case <-ctx.Done():
						e.execMgr.CancelOther("")
						conversation = append(conversation, Message{Role: "tool", ToolCallID: tc.ID, Content: "[interrupted]", Name: toolName})
						out <- StreamEvent{Type: "tool_result", Tool: toolName, Content: "[interrupted]", ToolCallID: tc.ID}
						continue
					default:
					}

					tool, ok := e.registry.Get(toolName)
					var result string
					var errStr string
					if !ok {
						errStr = fmt.Sprintf("unknown tool: %s", toolName)
						result = errStr
					} else {
						needsApproval := false
						if checker, ok := tool.(tools.ApprovalChecker); ok {
							needsApproval = checker.RequiresApproval()
						}

						if needsApproval {
							out <- StreamEvent{
								Type:       "approval_required",
								Tool:       toolName,
								ToolCallID: tc.ID,
								Data:       args,
							}

							approvalCh := make(chan bool, 1)
							e.mu.Lock()
							e.approvalChans[tc.ID] = approvalCh
							e.mu.Unlock()

							select {
							case approved := <-approvalCh:
								if !approved {
									result = fmt.Sprintf("User denied execution of %s", toolName)
									errStr = result
									goto appendResult
								}
							case <-ctx.Done():
								e.mu.Lock()
								delete(e.approvalChans, tc.ID)
								e.mu.Unlock()
								return
							}
						}

						e.logger.Info("running tool", "name", toolName)
						if streaming, ok := tool.(tools.StreamingRunner); ok {
							bgCtx, toolCancel := context.WithCancel(context.Background())
							exec := e.execMgr.Start(tc.ID, toolName, toolCancel)

							res, err := streaming.RunStreaming(bgCtx, args, func(chunk string) {
								exec.AppendLine(chunk)
								select {
								case out <- StreamEvent{Type: "tool_output", Tool: toolName, Content: chunk, ToolCallID: tc.ID}:
								case <-ctx.Done():
								}
							})

							exitCode := 0
							if err != nil {
								if exec.WasStoppedByUser() {
									result = "[stopped by user]\n"
									if len(exec.Lines()) > 0 {
										result += "Output before stop:\n" + strings.Join(exec.Lines(), "")
									}
									exitCode = 130
								} else {
									errStr = err.Error()
									result = errStr
									exitCode = 1
								}
							} else {
								result = res
								if strings.HasPrefix(res, "exit:") {
									var exitMatch int
									fmt.Sscanf(res, "exit: %d", &exitMatch)
									exitCode = exitMatch
								}
							}
							exec.Finish(exitCode)
							e.execMgr.Remove(tc.ID)
						} else {
							res, err := tool.Run(ctx, args)
							if err != nil {
								errStr = err.Error()
								result = errStr
							} else {
								result = res
							}
						}
					}

				appendResult:
					toolMsg := Message{
						Role:       "tool",
						ToolCallID: tc.ID,
						Content:    truncateOutput(result),
						Name:       toolName,
					}
					conversation = append(conversation, toolMsg)

					evt := StreamEvent{Type: "tool_result", Tool: toolName, Content: truncateOutput(result), ToolCallID: tc.ID}
					if errStr != "" {
						evt.Content = errStr
					}
					out <- evt
				}
				continue // loop back to LLM with tool results
			}

			if fullContent.Len() > 0 {
				conversation = append(conversation, Message{Role: "assistant", Content: fullContent.String()})
			}
			out <- StreamEvent{Type: "done"}
			return
		}

		out <- StreamEvent{Type: "error", Content: fmt.Sprintf("exceeded max tool rounds (%d)", maxRounds)}
	}()

	return out
}

func (e *Engine) streamChat(ctx context.Context, req LLMRequest) (<-chan LLMChunk, error) {
	body, _ := json.Marshal(req)

	httpReq, _ := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+e.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("llm request: %w", err)
	}

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("llm error %d: %s", resp.StatusCode, string(body))
	}

	out := make(chan LLMChunk, 32)
	go func() {
		defer resp.Body.Close()
		defer close(out)

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}
			var chunk LLMChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}
			select {
			case out <- chunk:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, nil
}

func (e *Engine) buildToolDefs() []any {
	var defs []any
	for _, tool := range e.registry.All() {
		defs = append(defs, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        tool.Name(),
				"description": tool.Description(),
				"parameters":  tool.Parameters(),
			},
		})
	}
	return defs
}

func sanitizeMessages(msgs []Message) []Message {
	out := make([]Message, 0, len(msgs))
	i := 0
	for i < len(msgs) {
		m := msgs[i]

		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			out = append(out, m)

			pending := make(map[string]bool, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				if tc.ID != "" {
					pending[tc.ID] = true
				}
			}

			i++
			for i < len(msgs) && msgs[i].Role == "tool" {
				out = append(out, msgs[i])
				delete(pending, msgs[i].ToolCallID)
				i++
			}

			for id := range pending {
				out = append(out, Message{
					Role:       "tool",
					ToolCallID: id,
					Content:    "[no result recorded]",
				})
			}
			continue
		}

		if m.Role == "tool" {
			i++
			continue
		}

		out = append(out, m)
		i++
	}
	return out
}
