package gitlab

import (
	"context"
	"net/http"
	"time"

	"github.com/pablodz/methys/internal/connectors"
)

func New() *connectors.Connector {
	return &connectors.Connector{
		Name: "gitlab", Description: "GitLab repositories and CI/CD", Icon: "🦊", Category: "codigo",
		PromptHint: `GitLab is connected. Git authentication is pre-configured via the credential store — use git_clone, git_read_file, git_list_files, git_search, git_log, or raw git commands for all repository operations. Do NOT use curl with tokens for source code access. The GITLAB_TOKEN env var is available for GitLab API operations only (issues, merge requests, pipelines, project metadata). Use exec_command with curl -H "PRIVATE-TOKEN: $GITLAB_TOKEN" for API calls that git cannot perform.`,
		HealthCheck: func(ctx context.Context, token string) (bool, error) {
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://gitlab.com/api/v4/user", nil)
			req.Header.Set("PRIVATE-TOKEN", token)
			cl := &http.Client{Timeout: 10 * time.Second}
			resp, _ := cl.Do(req)
			if resp != nil {
				resp.Body.Close()
			}
			return resp != nil && resp.StatusCode == 200, nil
		},
	}
}

var getToken func() string

func SetTokenProvider(fn func() string) { getToken = fn }
func GetToken() string                  { return getToken() }
