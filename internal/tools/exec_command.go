package tools

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

type ExecTool struct{}

func (e *ExecTool) Name() string { return "exec_command" }
func (e *ExecTool) Description() string {
	return "Execute any shell command. Use this for system operations, docker management (start/stop/rm), package installs, file operations, and any task not covered by other tools. Returns stdout and stderr. Commands run via bash -c. WARNING: outputs >20KB are saved to a temp file instead of being sent inline — use jq, head, tail, grep, or python to explore them."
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

var _ Tool = (*ExecTool)(nil)
var _ StreamingRunner = (*ExecTool)(nil)
