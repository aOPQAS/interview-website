package server

import (
	"github.com/gofiber/fiber/v2"
)

type getRequestUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) GetRequestUser(c *fiber.Ctx) error {
	var req getRequestUser

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetStudentByEmailAndPassword(req.Email, req.Password)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}
