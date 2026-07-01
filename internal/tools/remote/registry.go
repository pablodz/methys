package remote

import (
	"os"

	"github.com/pablodz/methys/internal/tools"
)

func RegisterIfConfigured(r *tools.Registry) {
	if os.Getenv("GITLAB_TOKEN") != "" {
		r.Register(&GitLabTool{})
	}
	if os.Getenv("KUBECONFIG_CONTENT") != "" {
		r.Register(&KubernetesTool{
			KubeconfigProvider: func() string {
				return os.Getenv("KUBECONFIG_CONTENT")
			},
		})
	}
	if os.Getenv("AWS_ACCESS_KEY_ID") != "" {
		r.Register(&AWSCLITool{})
	}
}
