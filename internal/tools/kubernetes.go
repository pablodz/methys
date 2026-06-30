package tools

import (
	"context"
	"strings"
)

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

var _ Tool = (*KubernetesTool)(nil)
