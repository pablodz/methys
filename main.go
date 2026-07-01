package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/pablodz/methys/handlers"
)

//go:embed static
var staticFiles embed.FS

func main() {
	app := fiber.New()

	// Request logging
	app.Use(logger.New())

	// Static files (embedded)
	subFS, _ := fs.Sub(staticFiles, "static")
	staticFS := http.FS(subFS)
	app.Get("/*", adaptor.HTTPHandler(http.FileServer(staticFS)))

	// Auth middleware
	app.Use(func(c fiber.Ctx) error {
		if c.Path() == "/api/auth" {
			return c.Next()
		}
		password := os.Getenv("OPENCODE_SERVER_PASSWORD")
		if password == "" {
			return c.Next()
		}
		auth := c.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") && strings.TrimPrefix(auth, "Bearer ") == password {
			return c.Next()
		}
		return c.SendStatus(fiber.StatusUnauthorized)
	})

	// Routes
	app.Post("/api/auth", handlers.HandleAuth)
	app.Post("/api/kubeconfig", handlers.HandleKubeconfig)
	app.Post("/api/gitlab-token", handlers.HandleGitlabToken)
	app.Post("/api/git-config", handlers.HandleGitConfig)
	app.Post("/api/aws-credentials", handlers.HandleAWSCredentials)
	app.Post("/api/sync-repos", handlers.HandleSyncRepos)

	port := os.Getenv("KUBECONFIG_UI_PORT")
	if port == "" {
		port = "4097"
	}
	if os.Getenv("OPENCODE_SERVER_PASSWORD") != "" {
		fmt.Fprintf(os.Stderr, "[methys] Auth enabled\n")
	}
	fmt.Fprintf(os.Stderr, "[methys] Listening on 0.0.0.0:%s\n", port)
	if err := app.Listen("0.0.0.0:" + port); err != nil {
		fmt.Fprintf(os.Stderr, "[methys] error: %v\n", err)
		os.Exit(1)
	}
}
