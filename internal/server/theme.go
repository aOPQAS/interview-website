package server

import "github.com/gofiber/fiber/v2"

type getThemeRequest struct {
	Idx       string `json:"idx"`
	ChapterID string `json:"chapter_id"`
	Name      string `json:"name"`
}

func (s *Server) GetThemes(c *fiber.Ctx) error {
	var req getThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	// s.deps.TG.Notify("функция getTheme была вызвана")

	resp, err := s.Deps.PG.GetThemes(req.Idx, req.ChapterID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type CreateThemeRequest struct {
	Idx         string `json:"idx"`
	ChapterID   string `json:"chapter_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) CreateTheme(c *fiber.Ctx) error {
	var req CreateThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateTheme(req.Idx, req.ChapterID, req.Name, req.Description)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

type updateThemeRequest struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx"`
	ChapterID   string `json:"chapter_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) UpdateTheme(c *fiber.Ctx) error {
	var req updateThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateTheme(UpdateThemeRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

type deleteThemeRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteTheme(c *fiber.Ctx) error {
	var req deleteThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteTheme(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
