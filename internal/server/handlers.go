package server

import (
	"github.com/gofiber/fiber/v2"
)

type getStudentRequest struct {
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
	Level    int    `json:"level"`
}

// curl -X 'POST' -H "Content-type: application/json"  localhost:8080/api/students -d '{"name":"yarik"}' | jq .

func (s *Server) GetStudents(c *fiber.Ctx) error {
	var req getStudentRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.deps.PG.GetStudents(req.Name, req.Lastname, req.Level)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}
