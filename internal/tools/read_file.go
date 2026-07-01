package tools

import (
	"context"
	"fmt"
	"os"
	"strings"
)

type ReadTool struct{}

func (r *ReadTool) Name() string { return "read" }
func (r *ReadTool) Description() string {
	return "Read a file with line offset and limit support. Use offset (0-based) and limit (max lines) to read files in chunks. Returns up to limit lines starting from offset."
}
func (r *ReadTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"file_path": map[string]any{"type": "string", "description": "Absolute path to the file to read"},
			"offset":    map[string]any{"type": "integer", "description": "Line number to start from (0-based)", "default": 0},
			"limit":     map[string]any{"type": "integer", "description": "Maximum number of lines to return", "default": 200},
		},
		"required": []string{"file_path"},
	}
}
func (r *ReadTool) Run(ctx context.Context, args map[string]any) (string, error) {
	filePath, _ := args["file_path"].(string)
	if filePath == "" {
		return "", fmt.Errorf("file_path is required")
	}

	offset, _ := args["offset"].(float64)
	limit, _ := args["limit"].(float64)

	if limit <= 0 {
		limit = 200
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	start := int(offset)
	if start > len(lines) {
		start = len(lines)
	}
	end := start + int(limit)
	if end > len(lines) {
		end = len(lines)
	}

	selected := lines[start:end]
	totalLines := len(lines)

	var b strings.Builder
	for i, line := range selected {
		fmt.Fprintf(&b, "%6d\t%s\n", start+i, line)
	}

	info := fmt.Sprintf("File: %s\nLines %d-%d of %d (showing %d)\n\n%s",
		filePath, start, end-1, totalLines, len(selected), b.String())

	return info, nil
}

var _ Tool = (*ReadTool)(nil)
