package server

import (
	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/internal/middleware"
	"github.com/BackendTigr/Backend2/internal/safety/ddos"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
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

	s.App.Use(ddos.RateLimitMiddleware())
	// panic recovery
	// s.App.Use(recover.New(
	// 	recover.Config{
	// 		Next:             nil,
	// 		EnableStackTrace: true,
	// 	},
	// ))

	// status checks
	s.App.Get("/healthz", s.healthzHandler)

	s.App.Use("/protected", middleware.FiberAuthMiddleware)

	api := s.App.Group("/api") // localhost:8080/api

	api.Post("/students", s.GetStudents)
	api.Post("/students/create", s.CreateStudent)
	api.Post("/students/update", s.UpdateStudent)
	api.Post("/students/delete", s.DeleteStudent)

	// localhost:8080/api/themes
	api.Post("/themes", s.GetThemes)
	api.Post("/themes/create", s.CreateTheme)
	api.Post("/themes/update", s.UpdateTheme)
	api.Post("/themes/delete", s.DeleteTheme)

	// localhost:8080/api/mentors
	api.Post("/mentors", s.GetMentors)
	api.Post("/mentors/create", s.CreateMentor)
	api.Post("/mentors/update", s.UpdateMentor)
	api.Post("/mentors/delete", s.DeleteMentor)

	// localhost:8080/api/courses
	api.Post("/courses", s.GetCourses)
	api.Post("/courses/create", s.CreateCourse)
	api.Post("/courses/update", s.UpdateCourse)
	api.Post("/courses/delete", s.DeleteCourse)

	// localhost:8080/api/chapters
	api.Post("/chapters", s.GetChapters)
	api.Post("/chapters/create", s.CreateChapter)
	api.Post("/chapters/update", s.UpdateChapter)
	api.Post("/chapters/delete", s.DeleteChapter)

	// localhost:8080/api/questions
	api.Post("/questions", s.GetQuestions)
	api.Post("/questions/create", s.CreateQuestion)
	api.Post("/questions/update", s.UpdateQuestion)
	api.Post("/questions/delete", s.DeleteQuestion)

	api.Post("/generate/career", s.GenerateCareerRecommendations)
	api.Post("/generate/avatar", s.GenerateAvatar)
	api.Post("/generate/simple_avatar")

	// localhost:8080/api/registration
	api.Post("/registration", s.Registration)

	api.Get("/protected/test", s.TestHandler)

	s.App.Get("/swagger/*", swagger.HandlerDefault) // default

	s.App.Get("/swagger/*", swagger.New(swagger.Config{ // custom
		URL:         "http://example.com/doc.json",
		DeepLinking: false,
		// Expand ("list") or Collapse ("none") tag groups by default
		DocExpansion: "none",
		// Prefill OAuth ClientId on Authorize popup
		OAuth: &swagger.OAuthConfig{
			AppName:  "OAuth Provider",
			ClientId: "21bb4edc-05a7-4afc-86f1-2e151e4ba6e2",
		},
		// Ability to change OAuth2 redirect uri location
		OAuth2RedirectUrl: "http://localhost:8080/swagger/oauth2-redirect.html",
	}))

	// s.App.Get("/captcha-key", s.GetCaptchaKey)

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

// func (s *Server) GetCaptchaKey(c *fiber.Ctx) error {
// 	return c.JSON(fiber.Map{
// 		"site_key": ddos.GetHCaptchaSiteKey(),
// 	})
// }
