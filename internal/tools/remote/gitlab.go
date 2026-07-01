package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type GitLabTool struct{}

func (g *GitLabTool) Name() string { return "gitlab" }
func (g *GitLabTool) Description() string {
	return "Access GitLab via API. Supports listing projects, reading files, searching code, and managing merge requests. Set GITLAB_TOKEN env var to enable."
}
func (g *GitLabTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"operation": map[string]any{
				"type": "string",
				"enum": []any{"list_projects", "get_file", "search_code", "list_merge_requests", "get_merge_request", "list_pipelines"},
				"description": "Operation to perform:\n- list_projects: list your GitLab projects (membership=true; filter by visibility e.g. 'private', 'public')\n- get_file: read a file from a repository\n- search_code: search code across projects\n- list_merge_requests: list MRs in a project\n- get_merge_request: get MR details\n- list_pipelines: list pipelines in a project",
			},
			"search":            map[string]any{"type": "string", "description": "Search query (for list_projects and search_code)"},
			"visibility":        map[string]any{"type": "string", "enum": []any{"private", "public", "internal"}, "description": "Filter projects by visibility (for list_projects)"},
			"project_path":      map[string]any{"type": "string", "description": "Project path (e.g. 'group/subgroup/project')"},
			"file_path":         map[string]any{"type": "string", "description": "File path within the repository (e.g. 'src/main.go')"},
			"ref":               map[string]any{"type": "string", "description": "Branch, tag, or commit SHA"},
			"merge_request_iid": map[string]any{"type": "integer", "description": "Merge Request IID"},
		},
		"required": []string{"operation"},
	}
}

func (g *GitLabTool) Run(ctx context.Context, args map[string]any) (string, error) {
	token := os.Getenv("GITLAB_TOKEN")
	if token == "" {
		return "", fmt.Errorf("gitlab: GITLAB_TOKEN not configured — set it in Settings > Env Vars")
	}

	operation, _ := args["operation"].(string)
	switch operation {
	case "list_projects":
		return g.listProjects(ctx, token, args)
	case "get_file":
		return g.getFile(ctx, token, args)
	case "search_code":
		return g.searchCode(ctx, token, args)
	case "list_merge_requests":
		return g.listMergeRequests(ctx, token, args)
	case "get_merge_request":
		return g.getMergeRequest(ctx, token, args)
	case "list_pipelines":
		return g.listPipelines(ctx, token, args)
	default:
		return "", fmt.Errorf("unknown gitlab operation: %s", operation)
	}
}

func (g *GitLabTool) doRequest(ctx context.Context, token, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("PRIVATE-TOKEN", token)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gitlab request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 200_000))
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("gitlab API error %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (g *GitLabTool) listProjects(ctx context.Context, token string, args map[string]any) (string, error) {
	search, _ := args["search"].(string)
	visibility, _ := args["visibility"].(string)
	url := "https://gitlab.com/api/v4/projects?per_page=20&simple=true&membership=true"
	if search != "" {
		url += "&search=" + search
	}
	if visibility != "" {
		url += "&visibility=" + visibility
	}
	body, err := g.doRequest(ctx, token, url)
	if err != nil {
		return "", err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Found %d projects:\n\n", len(raw))
	for _, item := range raw {
		var p struct {
			ID                int    `json:"id"`
			PathWithNamespace string `json:"path_with_namespace"`
			Description       string `json:"description"`
			Visibility        string `json:"visibility"`
		}
		json.Unmarshal(item, &p)
		fmt.Fprintf(&b, "  %s\n    id: %d | visibility: %s\n    %s\n\n", p.PathWithNamespace, p.ID, p.Visibility, p.Description)
	}
	return b.String(), nil
}

func (g *GitLabTool) getFile(ctx context.Context, token string, args map[string]any) (string, error) {
	projectPath, _ := args["project_path"].(string)
	filePath, _ := args["file_path"].(string)
	ref, _ := args["ref"].(string)
	if projectPath == "" || filePath == "" {
		return "", fmt.Errorf("project_path and file_path are required for get_file")
	}
	encodedProject := strings.ReplaceAll(projectPath, "/", "%2F")
	encodedFile := strings.ReplaceAll(filePath, "/", "%2F")
	url := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s?raw=true", encodedProject, encodedFile)
	if ref != "" {
		url += "&ref=" + ref
	}
	body, err := g.doRequest(ctx, token, url)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (g *GitLabTool) searchCode(ctx context.Context, token string, args map[string]any) (string, error) {
	search, _ := args["search"].(string)
	if search == "" {
		return "", fmt.Errorf("search query is required for search_code")
	}
	body, err := g.doRequest(ctx, token, "https://gitlab.com/api/v4/search?scope=blobs&search="+search)
	if err != nil {
		return "", err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "No results found.", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Found %d results:\n\n", len(raw))
	for _, item := range raw {
		var r struct {
			ProjectID string `json:"project_id"`
			Filename  string `json:"filename"`
			Ref       string `json:"ref"`
			Data      string `json:"data"`
		}
		json.Unmarshal(item, &r)
		fmt.Fprintf(&b, "  %s (%s)\n    %s\n\n", r.Filename, r.Ref, truncate(r.Data, 300))
	}
	return b.String(), nil
}

func (g *GitLabTool) listMergeRequests(ctx context.Context, token string, args map[string]any) (string, error) {
	projectPath, _ := args["project_path"].(string)
	if projectPath == "" {
		return "", fmt.Errorf("project_path is required for list_merge_requests")
	}
	encodedProject := strings.ReplaceAll(projectPath, "/", "%2F")
	body, err := g.doRequest(ctx, token, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/merge_requests?state=opened&per_page=20", encodedProject))
	if err != nil {
		return "", err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Merge requests for %s:\n\n", projectPath)
	for _, item := range raw {
		var mr struct {
			IID    int    `json:"iid"`
			Title  string `json:"title"`
			State  string `json:"state"`
			WebURL string `json:"web_url"`
			Source string `json:"source_branch"`
			Target string `json:"target_branch"`
			Author struct {
				Name string `json:"name"`
			} `json:"author"`
		}
		json.Unmarshal(item, &mr)
		fmt.Fprintf(&b, "  !%d %s\n    by %s | %s -> %s\n    %s\n\n", mr.IID, mr.Title, mr.Author.Name, mr.Source, mr.Target, mr.WebURL)
	}
	return b.String(), nil
}

func (g *GitLabTool) getMergeRequest(ctx context.Context, token string, args map[string]any) (string, error) {
	projectPath, _ := args["project_path"].(string)
	mrIID, _ := args["merge_request_iid"].(float64)
	if projectPath == "" || mrIID == 0 {
		return "", fmt.Errorf("project_path and merge_request_iid are required for get_merge_request")
	}
	encodedProject := strings.ReplaceAll(projectPath, "/", "%2F")
	body, err := g.doRequest(ctx, token, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/merge_requests/%.0f", encodedProject, mrIID))
	if err != nil {
		return "", err
	}
	var mr struct {
		IID          int    `json:"iid"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		State        string `json:"state"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		WebURL       string `json:"web_url"`
		Author       struct {
			Name string `json:"name"`
		} `json:"author"`
		DiffRefs struct {
			BaseSHA  string `json:"base_sha"`
			HeadSHA  string `json:"head_sha"`
			StartSHA string `json:"start_sha"`
		} `json:"diff_refs"`
	}
	if err := json.Unmarshal(body, &mr); err != nil {
		return "", err
	}
	return fmt.Sprintf("!%d %s\nby %s | state: %s\n%s -> %s\n\n%s\n\n%s\n\nBase: %s\nHead: %s",
		mr.IID, mr.Title, mr.Author.Name, mr.State, mr.SourceBranch, mr.TargetBranch, mr.WebURL, mr.Description,
		mr.DiffRefs.BaseSHA, mr.DiffRefs.HeadSHA), nil
}

func (g *GitLabTool) listPipelines(ctx context.Context, token string, args map[string]any) (string, error) {
	projectPath, _ := args["project_path"].(string)
	if projectPath == "" {
		return "", fmt.Errorf("project_path is required for list_pipelines")
	}
	encodedProject := strings.ReplaceAll(projectPath, "/", "%2F")
	body, err := g.doRequest(ctx, token, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/pipelines?per_page=20", encodedProject))
	if err != nil {
		return "", err
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Pipelines for %s:\n\n", projectPath)
	for _, item := range raw {
		var p struct {
			ID     int    `json:"id"`
			Ref    string `json:"ref"`
			Status string `json:"status"`
			WebURL string `json:"web_url"`
		}
		json.Unmarshal(item, &p)
		fmt.Fprintf(&b, "  #%d %s → %s\n    %s\n\n", p.ID, p.Ref, p.Status, p.WebURL)
	}
	return b.String(), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
