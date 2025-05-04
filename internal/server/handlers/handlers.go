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

type createStudentRequest struct {
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`
}

func (s *Server) CreateStudent(c *fiber.Ctx) error {
	var req createStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.deps.PG.CreateStudent(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

type updateStudentRequest struct {
	ID       string `json:"id" db:"id"` // UUID
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`

	Level      int `json:"level" db:"level"`
	Experience int `json:"experience" db:"experience"`

	IsSubscribed   bool    `json:"is_subscribed" db:"is_subscribed"`
	SubscribedTime float64 `json:"subscribed_time" db:"subscribed_time"`
}

func (s *Server) UpdateStudent(c *fiber.Ctx) error {
	var req updateStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.deps.PG.UpdateStudent(updateStudentRequestToStudentDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

type deleteStudentRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteStudent(c *fiber.Ctx) error {
	var req deleteStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.deps.PG.DeleteStudent(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

type getMentorRequest struct {
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
}

func (s *Server) GetMentors(c *fiber.Ctx) error {
	var req getMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetMentors(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}
	return c.JSON(resp)
}

type getCourseRequest struct {
	Name        string `json:"name"`
	CoursePrice int    `json:"course_price"`
}

func (s *Server) GetCourses(c *fiber.Ctx) error {
	var req getCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetCourses(req.Name, req.CoursePrice)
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

func (s *Server) GetChapters(c *fiber.Ctx) error {
	var req getChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetChapters(req.Idx, req.CourseID, req.Name)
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

func (s *Server) GetThemes(c *fiber.Ctx) error {
	var req getThemeRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	// s.deps.TG.Notify("функция getTheme была вызвана")

	resp, err := s.deps.PG.GetThemes(req.Idx, req.ChapterID, req.Name)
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

func (s *Server) GetQuestions(c *fiber.Ctx) error {
	var req getQuestionRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetQuestions(req.Idx, req.ThemeID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type getRequestUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) GetRequestUser(c *fiber.Ctx) error {
	var req getRequestUser

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetStudentByEmailAndPassword(req.Email, req.Password)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}
