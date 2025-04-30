package pgsql

import (
	"fmt"
	"time"

	"github.com/BackendTigr/Backend2/pkg/models"
	"github.com/google/uuid"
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

func (c *Client) CreateStudent(name, lastname string) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("student").Columns(
		"id",
		"name",
		"lastname",
	).Values(
		createdID,
		name,
		lastname,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateStudent: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateStudent(req models.Student) error {
	s := c.GetSession()

	stmt := s.Update("student").SetMap(map[string]interface{}{
		"name":            req.Name,
		"lastname":        req.Lastname,
		"level":           req.Level,
		"experience":      req.Experience,
		"is_subscribed":   req.IsSubscribed,
		"subscribed_time": req.SubscribedTime,
		"updated_at":      req.UpdatedAt,
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateStudent: %w", err)
	}

	return nil
}

func (c *Client) DeleteStudent(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("student").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteStudent: %w", err)
	}

	return nil
}

func (c *Client) RegisterUser(email string, password []byte, createdAt, updatedAt time.Time) error {
	session := c.GetSession()
	_, err := session.Exec(`INSERT INTO users (email, password, created_at, updated_at) VALUES (?, ?, ?, ?)`, email, password, createdAt, updatedAt)
	return err
}

func (c *Client) GetMentors(name string, lastname string) ([]models.Mentor, error) {
	m := c.GetSession()

	resp := []models.Mentor{}

	stmt := m.Select("*").From("mentor")

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	if len(lastname) != 0 {
		stmt = stmt.Where("lastname = ?", lastname)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get mentors: %w", err)
	}

	return resp, nil
}

func (c *Client) GetCourses(name string, coursePrice int) ([]models.Course, error) {
	cr := c.GetSession()

	resp := []models.Course{}

	stmt := cr.Select("*").From("course")

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	if coursePrice != 0 {
		stmt = stmt.Where("course_price = ?", coursePrice)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get course: %w", err)
	}

	return resp, nil
}

func (c *Client) GetChapters(idx string, courseID string, name string) ([]models.Chapter, error) {
	ch := c.GetSession()

	resp := []models.Chapter{}

	stmt := ch.Select("*").From("chapter")

	if len(idx) != 0 {
		stmt = stmt.Where("idx = ?", idx)
	}

	if len(courseID) != 0 {
		stmt = stmt.Where("course_id = ?", courseID)
	}

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get chapter: %w", err)
	}

	return resp, nil
}

func (c *Client) GetThemes(idx string, chapterid string, name string) ([]models.Theme, error) {
	t := c.GetSession()

	resp := []models.Theme{}

	stmt := t.Select("*").From("theme")

	if len(idx) != 0 {
		stmt = stmt.Where("idx = ?", idx)
	}

	if len(chapterid) != 0 {
		stmt = stmt.Where("chapter_id = ?", chapterid)
	}

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get theme: %w", err)
	}

	return resp, nil
}

func (c *Client) GetQuestions(idx string, themeid string, name string) ([]models.Question, error) {
	q := c.GetSession()

	resp := []models.Question{}

	stmt := q.Select("*").From("question")

	if len(idx) != 0 {
		stmt = stmt.Where("idx = ?", idx)
	}

	if len(themeid) != 0 {
		stmt = stmt.Where("theme_id = ?", themeid)
	}

	if len(name) != 0 {
		stmt = stmt.Where("name = ?", name)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get question: %w", err)
	}

	return resp, nil
}

func (c *Client) GetStudentByEmailAndPassword(email string, password string) ([]models.Student, error) {
	session := c.GetSession()

	resp := []models.Student{}

	stmt := session.Select("*").From("student")

	if len(email) != 0 {
		stmt = stmt.Where("email = ?", email)
	}

	if len(password) != 0 {
		stmt = stmt.Where("password = ?", password)
	}

	_, err := stmt.Load(&resp)
	if err != nil {
		return resp, fmt.Errorf("failed to get students: %w", err)
	}

	return resp, nil
}

// получаем пользователя по email
// передаем эту функция в аутентификацию чтобы получить пользователя
func (c *Client) GetStudentByEmail(email string) (*models.Student, error) {
	session := c.GetSession()

	var student models.Student

	stmt := session.Select("*").From("student").Where("email = ?", email)

	_, err := stmt.Load(&student)
	if err != nil {
		return nil, fmt.Errorf("failed to get students: %w", err)
	}

	return &student, nil
}
