package pgsql

import (
	"fmt"

	"github.com/BackendTigr/Backend2/pkg/models"
)

func (c *Client) GetStudents(name string, lastname string, level int) ([]models.Student, error) {
	s := c.GetSession()

	resp := []models.Student{}

	stmt := s.Select("*").From("student")

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	if len(lastname) != 0 {
		stmt = stmt.Where("lastname = ?", lastname)
	}

	if level != 0 {
		stmt = stmt.Where("level = ?", level)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get students: %w", err)
	}

	return resp, nil
}
