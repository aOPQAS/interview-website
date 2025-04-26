package server

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type registrationRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) Registration(c *fiber.Ctx) error {
	var req registrationRequest

	// Парсим тело запроса
	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	// Хешируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response{fiber.ErrUnauthorized.Message})
	}

	// Регистрация пользователя через клиент
	err = s.deps.PG.RegisterUser(req.Email, hashedPassword, time.Now(), time.Now())
	if err != nil {
		return s.InternalServerError(c, err)
	}

	// Успешный ответ
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "user registered successfully",
	})
}
