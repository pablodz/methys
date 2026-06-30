package tools

import "context"

type Input struct {
	Name      string
	Arguments map[string]any
}

type Output struct {
	ToolCallID string
	Content    string
	Error      string
}

type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any // JSON Schema for the LLM
	Run(ctx context.Context, args map[string]any) (string, error)
}

type ApprovalChecker interface {
	RequiresApproval() bool
}

type StreamingRunner interface {
	Tool
	RunStreaming(ctx context.Context, args map[string]any, onOutput func(chunk string)) (string, error)
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) All() []Tool {
	list := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	return list
}

func (r *Registry) Metadata() []map[string]any {
	meta := make([]map[string]any, 0, len(r.tools))
	for _, t := range r.tools {
		meta = append(meta, map[string]any{
			"name":        t.Name(),
			"description": t.Description(),
		})
	}
	return meta
}

func RegisterAll(r *Registry) {
	r.Register(&HTTPTool{})
	r.Register(&ExecTool{})
	r.Register(&WebSearchTool{})
	r.Register(&KubernetesTool{})
	r.Register(&AWSCLITool{})
}
