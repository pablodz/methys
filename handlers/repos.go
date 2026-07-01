package handlers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func HandleSyncRepos(c fiber.Ctx) error {
	var body struct {
		Urls []string `json:"urls"`
	}
	c.Bind().Body(&body)

	urls := body.Urls
	if len(urls) == 0 {
		urls = strings.Fields(os.Getenv("SYNC_REPOS"))
	}
	if len(urls) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "no URLs provided — set SYNC_REPOS or send {\"urls\":[...]}"})
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Status(200)

	c.RequestCtx().SetBodyStreamWriter(func(w *bufio.Writer) {
		emit := func(msg string) {
			data, _ := json.Marshal(map[string]string{"msg": msg})
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.Flush()
		}
		finish := func(status string) {
			data, _ := json.Marshal(map[string]string{"status": status})
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.Flush()
		}

		workspace := os.Getenv("WORKSPACE")
		if workspace == "" {
			workspace = "/workspace"
		}

		for i, url := range urls {
			url = strings.TrimSpace(url)
			if url == "" {
				continue
			}
			name := repoName(url)
			emit(fmt.Sprintf("[%d/%d] %s", i+1, len(urls), name))
			syncOne(workspace, url, name, emit)
		}
		finish("done")
	})

	return nil
}

func repoName(url string) string {
	url = strings.TrimRight(url, "/")
	url = strings.TrimRight(url, ".git")
	if i := strings.Index(url, "://"); i >= 0 {
		url = url[i+3:]
	}
	if i := strings.IndexByte(url, '/'); i >= 0 {
		return url[i+1:]
	}
	return url
}

func syncOne(workspace, url, name string, emit func(string)) {
	dir := filepath.Join(workspace, name)

	if _, err := os.Stat(dir); err == nil {
		emit("  removing...")
		os.RemoveAll(dir)
	}

	emit("  cloning...")
	os.MkdirAll(filepath.Dir(dir), 0755)
	cmd := exec.Command("git", "clone", "--depth", "1", "--single-branch", url, dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		emit(fmt.Sprintf("  FAIL: %s", errLine(string(out))))
	} else {
		emit("  OK")
	}
}

func errLine(s string) string {
	for _, line := range strings.Split(strings.TrimSpace(s), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "fatal:") || strings.HasPrefix(line, "error:") || strings.HasPrefix(line, "remote:") {
			return line
		}
	}
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if t := strings.TrimSpace(lines[i]); t != "" {
			return t
		}
	}
	return "unknown error"
}
