package server

import (
	"net/http"
	"time"

	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/pkg/log"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	App *fiber.App

	cfg  *Config
	deps *deps.Deps
}

type Config struct {
	ExposeMetrics bool
}

func New(cfg *Config, deps *deps.Deps) *Server {
	s := &Server{
		App: fiber.New(fiber.Config{}),

		cfg:  cfg,
		deps: deps,
	}

	s.App.Use(cors.New())

	// panic recovery
	s.App.Use(recover.New(
		recover.Config{
			Next:             nil,
			EnableStackTrace: true,
		},
	))

	if cfg.ExposeMetrics {
		log.Info("run metrics exposer...")
		go runMetricsExposer()
	}

	// status checks
	s.App.Get("/healthz", s.healthzHandler)

	return s
}

func (s *Server) healthzHandler(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func runMetricsExposer() {
	const (
		timeout = 5 * time.Second
		addr    = ":2112"
	)

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())

		srv := &http.Server{
			Addr:    addr,
			Handler: http.TimeoutHandler(mux, timeout, "request timeout"),
		}

		if err := srv.ListenAndServe(); err != nil {
			log.Fatal("failed to run metrics exposer")
		}
	}()
}

type response struct {
	Message string `json:"message"`
}

func (s *Server) ResponseOK(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(response{"ok"})
}

func (s *Server) InternalServerError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).
		JSON(response{err.Error()})
}

func (s *Server) BadRequest(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).
		JSON(response{err.Error()})
}

func (s *Server) Unauthorized(c *fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).
		JSON(response{fiber.ErrUnauthorized.Message})
}
