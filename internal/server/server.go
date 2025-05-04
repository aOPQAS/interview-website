package server

import (
	"github.com/BackendTigr/Backend2/internal/deps"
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

	s.App.Use("/protected", s.fiberAuthMiddleware)

	api := s.App.Group("/api") // localhost:8080/api

	api.Post("/students", s.GetStudents) // localhost:8080/api/students
	api.Post("/students/create", s.CreateStudent)
	api.Post("/students/update", s.UpdateStudent)
	api.Post("/students/delete", s.DeleteStudent)

	api.Post("/themes", s.GetThemes) // localhost:8080/api/themes

	api.Post("/mentors", s.GetMentors) // localhost:8080/api/mentors

	api.Post("/courses", s.GetCourses) // localhost:8080/api/courses

	api.Post("/chapters", s.GetChapters) // localhost:8080/api/chapters

	api.Post("/questions", s.GetQuestions) // localhost:8080/api/questions

	api.Post("/registration", s.Registration) // localhost:8080/api/registration

	s.App.Get("/protected/test", s.TestHandler)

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
