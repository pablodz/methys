package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pablodz/methys/internal/tools"
)

type KubernetesTool struct {
	KubeconfigProvider func() string // returns kubeconfig YAML content
	once               sync.Once
	kubeconfigPath     string
}

func (k *KubernetesTool) ensureKubeconfigPath() string {
	if k.KubeconfigProvider == nil {
		return ""
	}
	content := k.KubeconfigProvider()
	if content == "" {
		return ""
	}
	k.once.Do(func() {
		dir, err := os.MkdirTemp("", "methys-kube-*")
		if err != nil {
			return
		}
		path := filepath.Join(dir, "kubeconfig.yaml")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			return
		}
		k.kubeconfigPath = path
	})
	return k.kubeconfigPath
}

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
func (k *KubernetesTool) kubeconfigArg() []string {
	if p := k.ensureKubeconfigPath(); p != "" {
		return []string{"--kubeconfig", p}
	}
	return nil
}
func (k *KubernetesTool) Run(ctx context.Context, args map[string]any) (string, error) {
	op, _ := args["operation"].(string)
	resource, _ := args["resource"].(string)
	namespace, _ := args["namespace"].(string)
	flags, _ := args["flags"].(string)

	cmdArgs := make([]string, 0, 8)
	cmdArgs = append(cmdArgs, k.kubeconfigArg()...)
	cmdArgs = append(cmdArgs, op)
	if resource != "" {
		cmdArgs = append(cmdArgs, resource)
	}
	if namespace != "" {
		cmdArgs = append(cmdArgs, "-n", namespace)
	}
	if flags != "" {
		cmdArgs = append(cmdArgs, strings.Fields(flags)...)
	}

	return tools.RunCLI(ctx, "kubectl", cmdArgs...)
}
