package server

import "github.com/gofiber/fiber/v2"

type getQuestionRequest struct {
	Idx     string `json:"idx"`
	ThemeID string `json:"theme_id"`
	Name    string `json:"name"`
}

func (s *Server) GetQuestions(c *fiber.Ctx) error {
	var req getQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetQuestions(req.Idx, req.ThemeID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type CreateQuestionRequest struct {
	Idx         string `json:"idx"`
	ThemeID     string `json:"theme_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Answer      string `json:"answer"`
}

func (s *Server) CreateQuestion(c *fiber.Ctx) error {
	var req CreateQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateQuestion(req.Idx, req.ThemeID, req.Name, req.Description, req.Answer)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

type updateQuestionRequest struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx"`
	ThemeID     string `json:"theme_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Answer      string `json:"answer"`
}

func (s *Server) UpdateQuestion(c *fiber.Ctx) error {
	var req updateQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateQuestion(UpdateQuestionRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

type deleteQuestionRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteQuestion(c *fiber.Ctx) error {
	var req deleteQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteQuestion(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
