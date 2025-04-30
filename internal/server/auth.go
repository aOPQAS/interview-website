package server

import (
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

// Authenticate

// Simple -> login password (base64)

// jwt - access token и refresh token

// OAuth2 -> vk-trash, gmail, github

// login and get JWT (access and refresh tokens)
func (s *Server) Authenticate(c *fiber.Ctx) error {
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

<<<<<<< HEAD
	// проверяем формат данных
	// var input user
	// if err := c.BodyParser(&input); err != nil {
	// 	return newErrorResponse(c, http.StatusBadRequest, err.Error())
	// }

	// TODO:

	// 2. Получаем пользователя из базы по email
	// (и его захешированный пароль)

	// 3. Сравниваем введённый пароль с хешем
	// code...

	// 4. Генерируем access и refresh токены
	// code...
=======
	// check the data format
	var input user
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})
	}

	// TODO:

	// 2. Get the user from the database by email
	// (and his hashed password)
	student, err := s.deps.PG.GetStudentByEmail(input.Email)
	if err != nil || student == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})
	}

	// 3. Compare the entered password with the hash
	err = bcrypt.CompareHashAndPassword([]byte(student.Password), []byte(input.Password))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})

	}

	// 4. Generate access and refresh tokens
	accessToken, err := generateAccessToken(student.ID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})
	}

	refreshToken, err := generateRefreshToken(student.ID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})
	}

	// if everything is ok, then we return access and refresh tokens
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
>>>>>>> 3ee7e49 (added: functions for generating tokens, authorization function)
}

// обновление access и refresh токена
func (s *Server) RefreshAndAccess(c *fiber.Ctx) error {
	return nil
}

// защищённый эндпоинт, доступный только при валидном access токен
func (s *Server) TestHandler(c *fiber.Ctx) error {
	return nil
}
