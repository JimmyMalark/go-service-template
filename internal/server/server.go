package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/jimmymalark/go-service-template/internal/handlers"
)

type Server struct {
	cfg      *config.Config
	logger   *slog.Logger
	router   *chi.Mux
	http     *http.Server
	handlers *handlers.Handler
}

func New(
	cfg *config.Config,
	logger *slog.Logger,
	handlers *handlers.Handler,
) *Server {
	router := chi.NewRouter()

	s := &Server{
		cfg:      cfg,
		logger:   logger,
		router:   router,
		handlers: handlers,
	}

	s.registerMiddleware()
	s.registerRoutes()

	s.http = &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	return s
}

func (s *Server) Run() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
