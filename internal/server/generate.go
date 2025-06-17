package server

import (
	"github.com/BackendTigr/Backend2/internal/career"
	"github.com/gofiber/fiber/v2"
)

type generateAvatarRequest struct {
	Preferences []string `json:"preferences"`
}

func (s *Server) GenerateAvatar(c *fiber.Ctx) error {
	var req generateAvatarRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	data, err := s.Deps.PicSvc.GenerateAvatar(req.Preferences, 256)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	_ = data
	// todo: сохранить картинку как файл, продумать нейминг файлов

	return s.ResponseOK(c)
}

func (s *Server) GenerateSimpleAvatar(c *fiber.Ctx) error {
	return s.ResponseOK(c)
}

type generateCareerRecommendationsRequest struct {
	Questions map[string]string `json:"questions"`
}

func (s *Server) GenerateCareerRecommendations(c *fiber.Ctx) error {
	var req generateCareerRecommendationsRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	data, err := s.Deps.CareerSvc.GetRecommendations(req.Questions)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	err = career.GeneratePDFReport(data)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
