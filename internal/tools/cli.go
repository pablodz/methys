package tools

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func runCLI(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(cmd.Environ(), Environ()...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("%s command timed out after 120s", name)
		}
		return fmt.Sprintf("exit: %d\n%s", cmd.ProcessState.ExitCode(), string(out)), nil
	}
	return string(out), nil
}
