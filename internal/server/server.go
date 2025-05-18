package server

import (
	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/internal/server/handler"
	"github.com/BackendTigr/Backend2/internal/server/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type Server struct {
	App *fiber.App

	Deps *deps.Deps
}

func New(deps *deps.Deps) *Server {
	s := &Server{
		App: fiber.New(fiber.Config{}),

		Deps: deps,
	}

	s.App.Use(cors.New())

	// panic recovery
	s.App.Use(recover.New(
		recover.Config{
			Next:             nil,
			EnableStackTrace: true,
		},
	))

	// status checks
	s.App.Get("/healthz", s.healthzHandler)

	s.App.Use("/protected", middleware.FiberAuthMiddleware)

	api := s.App.Group("/api") // localhost:8080/api

	api.Post("/students", handler.GetStudents)
	api.Post("/students/create", handler.CreateStudent)
	api.Post("/students/update", handler.UpdateStudent)
	api.Post("/students/delete", handler.DeleteStudent)

	// localhost:8080/api/themes
	api.Post("/themes", handler.GetThemes)

	// localhost:8080/api/mentors
	api.Post("/mentors", handler.GetMentors)

	// localhost:8080/api/courses
	api.Post("/courses", handler.GetCourses)

	// localhost:8080/api/chapters
	api.Post("/chapters", handler.GetChapters)

	// localhost:8080/api/questions
	api.Post("/questions", handler.GetQuestions)

	// localhost:8080/api/registration
	api.Post("/registration", handler.Registration)

	api.Get("/protected/test", handler.TestHandler)

	return s
}

func (s *Server) healthzHandler(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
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
	return c.Status(fiber.StatusUnauthorized).JSON(response{fiber.ErrUnauthorized.Message})
}
