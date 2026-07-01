package remote

import (
	"os"

	"github.com/pablodz/methys/internal/tools"
)

func RegisterAll(r *tools.Registry) {
	r.Register(&GitLabTool{})
	r.Register(&KubernetesTool{
		KubeconfigProvider: func() string {
			return os.Getenv("KUBECONFIG_CONTENT")
		},
	})
	r.Register(&AWSCLITool{})
}
