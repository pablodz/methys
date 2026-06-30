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
	"github.com/pablodz/methys/internal/connectors"
	ge "github.com/pablodz/methys/internal/connectors/gitlab"
	"github.com/pablodz/methys/internal/db"
	"github.com/pablodz/methys/internal/tools"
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

	connReg := connectors.NewRegistry(store.DB, logger)
	connReg.Register(ge.New())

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

	app.Get("/api/config", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"model": cfg.Model, "connectors": len(connReg.All())})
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
