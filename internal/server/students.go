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

// @Summary Get Students
// @Tags students
// @Accept json
// @Produce json
// @Param data body getStudentsRequest true "users filter"
// @Success 200 {array} models.Student "response"
// @Router /api/students [post]
func (s *Server) GetStudents(c *fiber.Ctx) error {
	var req getStudentsRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetStudents(req.Name, req.Lastname, req.Level)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

type createStudentRequest struct {
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`
}

// @Summary Create Student
// @Tags students
// @Accept json
// @Produce json
// @Param data body createStudentRequest true "users filter"
// @Success 200 {object} models.Student "response"
// @Router /api/students/create [post]
func (s *Server) CreateStudent(c *fiber.Ctx) error {
	var req createStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateStudent(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

// @Summary Update Student
// @Tags students
// @Accept json
// @Produce json
// @Param data body updateStudentRequest true "users filter"
// @Success 200 {object} models.Student "response"
// @Router /api/students/update [post]
type updateStudentRequest struct {
	ID       string `json:"id" db:"id"`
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

	err := s.Deps.PG.UpdateStudent(UpdateStudentRequestToStudentDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

// @Summary Delete Student
// @Tags students
// @Accept json
// @Produce json
// @Param data body deleteStudentRequest true "users filter"
// @Success 200 {object} models.Student "response"
// @Router /api/students/delete [post]
type deleteStudentRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteStudent(c *fiber.Ctx) error {
	var req deleteStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteStudent(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
