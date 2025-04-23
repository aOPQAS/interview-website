package server

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// Authenticate

// Simple -> login password (base64)

// jwt - access token и refresh token

// OAuth2 -> vk-trash, gmail, github

// логин и получение JWT (access и refresh токены)
func (s *Server) Authenticate(c *fiber.Ctx) error {
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// проверяем формат данных
	var input user
	if err := c.BodyParser(&input); err != nil {
		return newErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	// TODO:

	// 2. Получаем пользователя из базы по email
	// (и его захешированный пароль)
	code...

	// 3. Сравниваем введённый пароль с хешем
	code...

	// 4. Генерируем access и refresh токены
	code...
}

// обновление access токена
func (s *Server) Refresh(c *fiber.Ctx) error {
	return nil
}

// защищённый эндпоинт, доступный только при валидном access токен
func (s *Server) TestHandler(c *fiber.Ctx) error {
	return nil
}
