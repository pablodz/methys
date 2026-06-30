package cloud

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"methys/internal/tools"
)

// kubernetesTool wraps kubectl commands
type KubernetesTool struct{}

func (k *KubernetesTool) Name() string { return "kubernetes" }
func (k *KubernetesTool) Description() string {
	return `Read-only Kubernetes inspection commands for quick lookups.
Operations:
- get: get resources (pods, deployments, services, nodes, etc.)
- describe: describe a resource
- logs: get pod logs
- events: get cluster events
- top: get resource usage

For write operations (create, delete, apply, edit, scale, rollout), use exec_command.
Examples:
  get pods -n default
  describe deployment myapp
  logs mypod -n production --tail=100`
}
func (k *KubernetesTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"operation": map[string]any{
				"type":        "string",
				"description": "kubectl operation: get, describe, logs, events, top",
				"enum":        []string{"get", "describe", "logs", "events", "top"},
			},
			"resource": map[string]any{
				"type":        "string",
				"description": "Resource type and name (e.g., 'pods', 'deployment/myapp', 'node')",
			},
			"namespace": map[string]any{
				"type":        "string",
				"description": "Kubernetes namespace",
			},
			"flags": map[string]any{
				"type":        "string",
				"description": "Additional kubectl flags (e.g., '--tail=100', '-o wide')",
			},
		},
		"required": []string{"operation"},
	}
}
func (k *KubernetesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	op, _ := args["operation"].(string)
	resource, _ := args["resource"].(string)
	namespace, _ := args["namespace"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := []string{op}
	if resource != "" {
		cmdArgs = append(cmdArgs, resource)
	}
	if namespace != "" {
		cmdArgs = append(cmdArgs, "-n", namespace)
	}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}

	return runCLI(ctx, "kubectl", cmdArgs...)
}

// AWSCLITool wraps AWS CLI commands
type AWSCLITool struct{}

func (a *AWSCLITool) Name() string { return "aws_cli" }
func (a *AWSCLITool) Description() string {
	return `Execute AWS CLI commands. Use for any AWS infrastructure tasks.
Examples: ec2 describe-instances, s3 ls, cloudwatch describe-alarms, eks describe-cluster`
}
func (a *AWSCLITool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"service": map[string]any{
				"type":        "string",
				"description": "AWS service (ec2, s3, eks, cloudwatch, lambda, rds, etc.)",
			},
			"operation": map[string]any{
				"type":        "string",
				"description": "AWS CLI operation (describe-instances, list-buckets, etc.)",
			},
			"flags": map[string]any{
				"type":        "string",
				"description": "Additional flags (e.g., '--region us-east-1 --output json')",
			},
		},
		"required": []string{"service", "operation"},
	}
}
func (a *AWSCLITool) Run(ctx context.Context, args map[string]any) (string, error) {
	service, _ := args["service"].(string)
	op, _ := args["operation"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := []string{service, op}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}

	return runCLI(ctx, "aws", cmdArgs...)
}

// GCloudTool wraps gcloud commands
type GCloudTool struct{}

func (g *GCloudTool) Name() string { return "gcloud" }
func (g *GCloudTool) Description() string {
	return `Execute Google Cloud CLI commands. Use for any GCP infrastructure tasks.
Examples: compute instances list, container clusters list, logging read`
}
func (g *GCloudTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"service": map[string]any{
				"type":        "string",
				"description": "GCP service (compute, container, logging, monitoring, etc.)",
			},
			"operation": map[string]any{
				"type":        "string",
				"description": "Operation (instances list, clusters describe, etc.)",
			},
			"flags": map[string]any{
				"type":        "string",
				"description": "Additional flags",
			},
		},
		"required": []string{"service", "operation"},
	}
}
func (g *GCloudTool) Run(ctx context.Context, args map[string]any) (string, error) {
	service, _ := args["service"].(string)
	op, _ := args["operation"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := []string{service, op}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}

	return runCLI(ctx, "gcloud", cmdArgs...)
}

// TerraformTool wraps terraform commands
type TerraformTool struct{}

func (t *TerraformTool) Name() string { return "terraform" }
func (t *TerraformTool) Description() string {
	return `Execute Terraform commands. Use for infrastructure-as-code operations.
Operations: init, plan, apply, destroy, state list, state show, output, validate`
}
func (t *TerraformTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"operation": map[string]any{
				"type":        "string",
				"description": "Terraform operation: init, plan, apply, destroy, state, output, validate, fmt",
			},
			"target": map[string]any{
				"type":        "string",
				"description": "Resource target or additional arguments",
			},
			"directory": map[string]any{
				"type":        "string",
				"description": "Working directory for terraform (must contain .tf files)",
			},
		},
		"required": []string{"operation"},
	}
}
func (t *TerraformTool) Run(ctx context.Context, args map[string]any) (string, error) {
	op, _ := args["operation"].(string)
	target, _ := args["target"].(string)
	dir, _ := args["directory"].(string)

	cmdArgs := []string{op}
	if target != "" {
		cmdArgs = append(cmdArgs, strings.Fields(target)...)
	}

	cmd := exec.CommandContext(ctx, "terraform", cmdArgs...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Args = append([]string{"terraform", "-no-color"}, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("exit: %d\n%s", cmd.ProcessState.ExitCode(), string(out)), nil
	}
	return string(out), nil
}

// DockerTool wraps docker commands (read-only)
type DockerTool struct{}

func (d *DockerTool) Name() string { return "docker" }
func (d *DockerTool) Description() string {
	return `Read-only Docker inspection commands for quick lookups.
Operations: ps, logs, inspect, stats

For container manipulation (start, stop, restart, rm, exec, run), use the exec_command tool instead.`
}
func (d *DockerTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"operation": map[string]any{
				"type":        "string",
				"description": "Docker operation: ps, logs, inspect, stats",
				"enum":        []string{"ps", "logs", "inspect", "stats"},
			},
			"target": map[string]any{
				"type":        "string",
				"description": "Container name or ID",
			},
			"flags": map[string]any{
				"type":        "string",
				"description": "Additional flags (e.g., '--tail=50')",
			},
		},
		"required": []string{"operation"},
	}
}
func (d *DockerTool) Run(ctx context.Context, args map[string]any) (string, error) {
	op, _ := args["operation"].(string)
	target, _ := args["target"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := []string{op}
	if target != "" {
		cmdArgs = append(cmdArgs, target)
	}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}
	return runCLI(ctx, "docker", cmdArgs...)
}

// ── helpers ─────────────────────────────────────────────

func runCLI(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("%s command timed out after 120s", name)
		}
		return fmt.Sprintf("exit: %d\n%s", cmd.ProcessState.ExitCode(), string(out)), nil
	}
	return string(out), nil
}

func RegisterAll(r *tools.Registry) {
	r.Register(&KubernetesTool{})
	r.Register(&AWSCLITool{})
	r.Register(&GCloudTool{})
	r.Register(&TerraformTool{})
	r.Register(&DockerTool{})
}
