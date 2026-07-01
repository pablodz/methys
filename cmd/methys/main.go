package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/pablodz/methys/internal/agent"
	"github.com/pablodz/methys/internal/chat"
	"github.com/pablodz/methys/internal/config"
	"github.com/pablodz/methys/internal/db"
	"github.com/pablodz/methys/internal/tools"
	"github.com/pablodz/methys/internal/tools/remote"
	"github.com/pablodz/methys/internal/web"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	store, err := db.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer store.Close()

	registry := tools.NewRegistry()

	tools.RegisterAll(registry)

	// Load env vars from DB before registering remote tools
	envVars, err := store.ListEnvVars()
	if err == nil {
		m := make(map[string]string, len(envVars))
		for _, v := range envVars {
			m[v.Key] = v.Value
		}
		tools.LoadEnv(m)
	}

	// Register remote-service tools only if their env vars are configured
	remote.RegisterIfConfigured(registry)

	engine := agent.New(agent.Options{
		Model:    cfg.Model,
		APIKey:   cfg.APIKey,
		BaseURL:  cfg.BaseURL,
		Registry: registry,
		System:   cfg.SystemPrompt,
		Logger:   logger,
	})

	app := fiber.New(fiber.Config{
		AppName:      "Methys",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))
	app.Use(fiberlogger.New())

	chatHandler := chat.NewHTTPHandler(engine, store, logger)
	app.Get("/ws", adaptor.HTTPHandler(chatHandler))

	app.Get("/health", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })

	app.Get("/api/conversations", func(c fiber.Ctx) error { return chat.FiberListConversations(c, store) })
	app.Get("/api/conversations/:id", func(c fiber.Ctx) error { return chat.FiberGetConversation(c, store) })
	app.Delete("/api/conversations/:id", func(c fiber.Ctx) error { return chat.FiberDeleteConversation(c, store) })

	app.Get("/api/tools", func(c fiber.Ctx) error {
		names := make([]string, 0, len(registry.All()))
		for _, t := range registry.All() {
			names = append(names, t.Name())
		}
		return c.JSON(fiber.Map{"tools": len(registry.All()), "list": names})
	})

	// tools metadata (declares required env vars and configured status)
	app.Get("/api/tools-config", func(c fiber.Ctx) error {
		toolList := []fiber.Map{
			{"id": "gitlab", "name": "GitLab", "description": "List projects, read files, search code, manage MRs and pipelines", "tool": "gitlab", "required_env": []string{"GITLAB_TOKEN"}, "configured": os.Getenv("GITLAB_TOKEN") != ""},
			{"id": "kubernetes", "name": "Kubernetes", "description": "Read-only kubectl commands for cluster inspection", "tool": "kubernetes", "required_env": []string{"KUBECONFIG_CONTENT"}, "configured": os.Getenv("KUBECONFIG") != ""},
			{"id": "aws", "name": "AWS CLI", "description": "AWS cloud resource management via CLI", "tool": "aws_cli", "required_env": []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_REGION"}, "configured": os.Getenv("AWS_ACCESS_KEY_ID") != ""},
		}
		for i, tl := range toolList {
			if reqEnv := tl["required_env"].([]string); len(reqEnv) > 0 {
				toolList[i]["env_vars"] = reqEnv
			}
		}
		return c.JSON(fiber.Map{"tools": toolList})
	})

	// env vars CRUD (syncs to in-memory store)
	app.Get("/api/env-vars", func(c fiber.Ctx) error {
		vars, err := store.ListEnvVars()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"env_vars": vars})
	})

	app.Post("/api/env-vars", func(c fiber.Ctx) error {
		var body struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		if err := c.Bind().JSON(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
		}
		if body.Key == "" {
			return c.Status(400).JSON(fiber.Map{"error": "key required"})
		}
		if err := store.SetEnvVar(body.Key, body.Value); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		tools.AppendEnv(body.Key, body.Value)
		logger.Info("env var saved", "key", body.Key)
		return c.JSON(fiber.Map{"ok": true})
	})

	app.Delete("/api/env-vars/:key", func(c fiber.Ctx) error {
		key := c.Params("key")
		if err := store.DeleteEnvVar(key); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		tools.RemoveEnv(key)
		logger.Info("env var deleted", "key", key)
		return c.JSON(fiber.Map{"ok": true})
	})

	app.Get("/*", adaptor.HTTPHandler(web.Handler()))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		addr := ":" + cfg.Port
		logger.Info("listening", "addr", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()
	<-ctx.Done()
	logger.Info("shutting down...")
	app.ShutdownWithTimeout(10 * time.Second)
}
