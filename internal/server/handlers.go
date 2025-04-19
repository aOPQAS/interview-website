package server

import (
	"github.com/gofiber/fiber/v2"
)

type getStudentsRequest struct {
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
	Level    int    `json:"level"`
}

// curl -X 'POST' -H "Content-type: application/json"  localhost:8080/api/students -d '{"name":"yarik"}' | jq .

func (s *Server) GetStudents(c *fiber.Ctx) error {
	var req getStudentsRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetStudents(req.Name, req.Lastname, req.Level)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type getMentorRequest struct {
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
}

func (s *Server) GetMentor(c *fiber.Ctx) error {
	var req getMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetMentor(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}
	return c.JSON(resp)
}

type getCourseRequest struct {
	Name        string `json:"name"`
	CoursePrice int    `json:"course_price"`
}

func (s *Server) GetCourse(c *fiber.Ctx) error {
	var req getCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetCourse(req.Name, req.CoursePrice)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type getChapterRequest struct {
	Idx      string `json:"idx"`
	CourseID string `json:"course_id"`
	Name     string `json:"name"`
}

func (s *Server) GetChapter(c *fiber.Ctx) error {
	var req getChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetChapter(req.Idx, req.CourseID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type getThemeRequest struct {
	Idx       string `json:"idx"`
	ChapterID string `json:"chapter_id"`
	Name      string `json:"name"`
}

func (s *Server) GetTheme(c *fiber.Ctx) error {
	var req getThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	// s.deps.TG.Notify("функция getTheme была вызвана")

	resp, err := s.deps.PG.GetTheme(req.Idx, req.ChapterID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type getQuestionRequest struct {
	Idx     string `json:"idx"`
	ThemeID string `json:"theme_id"`
	Name    string `json:"name"`
}

func (s *Server) GetQuestion(c *fiber.Ctx) error {
	var req getQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetQuestion(req.Idx, req.ThemeID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}
