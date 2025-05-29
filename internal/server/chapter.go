package server

import "github.com/gofiber/fiber/v2"

type getChapterRequest struct {
	Idx      string `json:"idx"`
	CourseID string `json:"course_id"`
	Name     string `json:"name"`
}

func (s *Server) GetChapters(c *fiber.Ctx) error {
	var req getChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetChapters(req.Idx, req.CourseID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type CreateChapterRequest struct {
	Idx         string `json:"idx"`
	CourseID    string `json:"course_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) CreateChapter(c *fiber.Ctx) error {
	var req CreateChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateChapter("", req.Idx, req.CourseID, req.Name, req.Description)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

type updateChapterRequest struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx"`
	CourseID    string `json:"course_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) UpdateChapter(c *fiber.Ctx) error {
	var req updateChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateChapter(UpdateChapterRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

type deleteChapterRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteChapter(c *fiber.Ctx) error {
	var req deleteChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteChapter(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
