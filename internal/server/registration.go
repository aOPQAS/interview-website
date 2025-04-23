package server

import (
	"database/sql"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func registration(c *fiber.Ctx, db *sql.DB) error {
	email := "charoyanlox@gmail.com"
	password := "123123"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return newErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	query := `INSERT INTO users (email, password) VALUES ($1, $2)`

	_, err = db.Exec(query, email, hashedPassword)
	if err != nil {
		return newErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "пользователь успешно зарегистрирован",
	})
}
