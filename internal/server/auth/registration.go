package server

import (
	"net/http"
	"time"

	"github.com/BackendTigr/Backend2/internal/server"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type registrationRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Registration(s *server.Server, c *fiber.Ctx) error {
	var req registrationRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return s.BadRequest(c, err)
	}

	err = s.Deps.PG.RegisterUser(req.Email, hashedPassword, time.Now(), time.Now())
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "user registered successfully",
	})
}
