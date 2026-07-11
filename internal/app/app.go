package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/jimmymalark/go-service-template/internal/handlers"
	"github.com/jimmymalark/go-service-template/internal/logger"
	"github.com/jimmymalark/go-service-template/internal/server"
)

type App struct {
	cfg    *config.Config
	logger *slog.Logger
	server *server.Server
}

// New builds the application and wires together all dependencies.
func New(cfg *config.Config) *App {
	log := logger.New()

	h := handlers.New(log)

	srv := server.New(cfg, log, h)

	return &App{
		cfg:    cfg,
		logger: log,
		server: srv,
	}
}

// Run starts the application.
func (a *App) Run() error {
	a.logger.Info(
		"starting HTTP server",
		"address", fmt.Sprintf("%s:%d", a.cfg.Server.Host, a.cfg.Server.Port),
	)

	return a.server.Run()
}

// Shutdown gracefully shuts down the application.
func (a *App) Shutdown(ctx context.Context) error {
	a.logger.Info("shutting down application")

	err := a.server.Shutdown(ctx)
	if err != nil {
		return err
	}

	a.logger.Info("application stopped")

	return nil
}
