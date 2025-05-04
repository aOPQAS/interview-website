package server

import (
	"net/http"

<<<<<<< HEAD
	"github.com/BackendTigr/Backend2/internal/server"
=======
	"github.com/BackendTigr/Backend2/internal/deps"

>>>>>>> 44af06c09489e5693aa200118fbab243c064d242
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Authenticate

// Simple -> login password (base64)

// jwt - access token и refresh token

// OAuth2 -> vk-trash, gmail, github

// login and get JWT (access and refresh tokens)
func Authenticate(s *server.Server, c *fiber.Ctx) error {
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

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

	// check the data format
	var input user
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": fiber.ErrUnauthorized.Message,
		})
	}

	// 2. Get the user from the database by email
	// (and his hashed password)
	student, err := s.Deps.PG.GetStudentByEmail(input.Email)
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
}

// обновление access и refresh токена
// обновляем access токен через refresh токен
// если refresh токен истек то мы просим пользователя залогиниться заново
func RefreshAndAccess(s *server.Server, c *fiber.Ctx) error {
	type request struct {
		RefreshToken string `json:"refresh_token"`
	}

	var input request
	if err := c.BodyParser(&input); err != nil || input.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Refresh token is required",
		})
	}

	token, err := jwt.ParseWithClaims(input.RefreshToken, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(signingRefreshKey), nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired refresh token",
		})
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Error parsing refresh token",
		})
	}

	newAccessToken, err := generateAccessToken(claims.Subject)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Failed to generate access token",
		})
	}

	// returning only access token because:
	// Refresh lives for a long time and does not need to be updated on every request
	// sending refresh_token to the client increases the risk of leakage (XSS attack)
	return c.JSON(fiber.Map{
		"access_token": newAccessToken,
	})
}

// protected endpoint, accessible only with a valid access token
func TestHandler(s *server.Server, c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "You have access to the protected route",
	})
}
