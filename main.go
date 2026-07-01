package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

//go:embed static
var staticFiles embed.FS

const kubeconfig = "/root/.kube/config"

func main() {
	app := fiber.New()

	// Static files (embedded)
	subFS, _ := fs.Sub(staticFiles, "static")
	staticFS := http.FS(subFS)
	app.Get("/*", adaptor.HTTPHandler(http.FileServer(staticFS)))

	// Auth middleware
	app.Use(func(c *fiber.Ctx) error {
		// /api/auth is public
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

	// Auth
	app.Post("/api/auth", func(c *fiber.Ctx) error {
		var v struct {
			Password string `json:"password"`
		}
		if err := c.BodyParser(&v); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		password := os.Getenv("OPENCODE_SERVER_PASSWORD")
		if password == "" || v.Password == password {
			return c.JSON(fiber.Map{"ok": true, "token": password})
		}
		return c.Status(401).JSON(fiber.Map{"error": "invalid password"})
	})

	// Kubeconfig
	app.Post("/api/kubeconfig", func(c *fiber.Ctx) error {
		body := c.Body()
		if len(body) == 0 {
			return c.Status(400).SendString("empty body")
		}
		if err := os.MkdirAll(filepath.Dir(kubeconfig), 0755); err != nil {
			return c.Status(500).SendString(err.Error())
		}
		if err := os.WriteFile(kubeconfig, body, 0600); err != nil {
			return c.Status(500).SendString(err.Error())
		}
		return c.SendString(fmt.Sprintf("kubeconfig written (%d bytes)", len(body)))
	})

	// GitLab Token
	app.Post("/api/gitlab-token", func(c *fiber.Ctx) error {
		var v struct {
			Token string `json:"token"`
		}
		if err := c.BodyParser(&v); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		if v.Token == "" {
			return c.Status(400).JSON(fiber.Map{"error": "empty token"})
		}
		if err := os.WriteFile("/root/.gitlab-token", []byte(v.Token), 0600); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"ok": true, "msg": "GitLab token saved"})
	})

	// Git Config
	app.Post("/api/git-config", func(c *fiber.Ctx) error {
		var v struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := c.BodyParser(&v); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		if v.Name != "" {
			exec.Command("git", "config", "--global", "user.name", v.Name).Run()
		}
		if v.Email != "" {
			exec.Command("git", "config", "--global", "user.email", v.Email).Run()
		}
		return c.JSON(fiber.Map{"ok": true, "msg": "Git config updated"})
	})

	// AWS Credentials
	app.Post("/api/aws-credentials", func(c *fiber.Ctx) error {
		var v struct {
			Key    string `json:"key"`
			Secret string `json:"secret"`
			Region string `json:"region"`
		}
		if err := c.BodyParser(&v); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "bad request"})
		}
		awsDir := filepath.Join(os.Getenv("HOME"), ".aws")
		if err := os.MkdirAll(awsDir, 0755); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		creds := "[default]\n"
		if v.Key != "" {
			creds += "aws_access_key_id = " + v.Key + "\n"
		}
		if v.Secret != "" {
			creds += "aws_secret_access_key = " + v.Secret + "\n"
		}
		if err := os.WriteFile(filepath.Join(awsDir, "credentials"), []byte(creds), 0600); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		if v.Region != "" {
			cfg := "[default]\nregion = " + v.Region + "\n"
			os.WriteFile(filepath.Join(awsDir, "config"), []byte(cfg), 0644)
		}
		return c.JSON(fiber.Map{"ok": true, "msg": "AWS credentials saved"})
	})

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
