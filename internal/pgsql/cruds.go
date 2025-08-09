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

func (c *Client) CreateMentor(name, lastname string) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("mentor").Columns(
		"id",
		"name",
		"lastname",
	).Values(
		createdID,
		name,
		lastname,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateMentor: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateMentor(req models.Mentor) error {
	s := c.GetSession()

	stmt := s.Update("mentor").SetMap(map[string]interface{}{
		"name":              req.Name,
		"lastname":          req.Lastname,
		"image_url":         req.ImageURL,
		"occupation":        req.Occupation,
		"company_name":      req.CompanyName,
		"grade":             req.Grade,
		"experience":        req.Experience,
		"description":       req.Description,
		"skills":            req.Skills,
		"services":          req.Services,
		"price_for_service": req.PriceForService,
		"updated_at":        req.UpdatedAt,
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateMentor: %w", err)
	}

	return nil
}

func (c *Client) DeleteMentor(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("mentor").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteMentor: %w", err)
	}

	return nil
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

func (c *Client) CreateCourse(name, description, imageURL string, coursePrice int) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("course").Columns(
		"id",
		"name",
		"description",
		"image_url",
		"course_price",
	).Values(
		createdID,
		name,
		description,
		imageURL,
		coursePrice,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateCourse: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateCourse(req models.Course) error {
	s := c.GetSession()

	stmt := s.Update("course").SetMap(map[string]interface{}{
		"name":         req.Name,
		"description":  req.Description,
		"image_url":    req.ImageURL,
		"course_price": req.CoursePrice,
		"updated_at":   float64(time.Now().Unix()),
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateCourse: %w", err)
	}

	return nil
}

func (c *Client) DeleteCourse(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("course").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteCourse: %w", err)
	}

	return nil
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

func (c *Client) CreateChapter(ID, Idx, CourseID, name, description string) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("chapter").Columns(
		"id",
		"idx",
		"course_id",
		"name",
		"description",
	).Values(
		createdID,
		Idx,
		CourseID,
		name,
		description,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateChapter: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateChapter(req models.Chapter) error {
	s := c.GetSession()

	stmt := s.Update("chapter").SetMap(map[string]interface{}{
		"id":          req.ID,
		"idx":         req.Idx,
		"course_id":   req.CourseID,
		"name":        req.Name,
		"description": req.Description,
		"updated_at":  float64(time.Now().Unix()),
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateChapter: %w", err)
	}

	return nil
}

func (c *Client) DeleteChapter(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("chapter").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteChapter: %w", err)
	}

	return nil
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

func (c *Client) CreateTheme(Idx, ChapterID, name, description string) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("theme").Columns(
		"id",
		"idx",
		"chapter_id",
		"name",
		"description",
	).Values(
		createdID,
		Idx,
		ChapterID,
		name,
		description,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateTheme: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateTheme(req models.Theme) error {
	s := c.GetSession()

	stmt := s.Update("theme").SetMap(map[string]interface{}{
		"id":          req.ID,
		"idx":         req.Idx,
		"chapter_id":  req.ChapterID,
		"name":        req.Name,
		"description": req.Description,
		"updated_at":  float64(time.Now().Unix()),
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateTheme: %w", err)
	}

	return nil
}

func (c *Client) DeleteTheme(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("theme").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteTheme: %w", err)
	}

	return nil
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

func (c *Client) CreateQuestion(Idx, ThemeID, name, description, answer string) (string, error) {
	s := c.GetSession()

	createdID := uuid.New().String()

	stmt := s.InsertInto("question").Columns(
		"id",
		"idx",
		"theme_id",
		"name",
		"description",
		"answer",
	).Values(
		createdID,
		Idx,
		ThemeID,
		name,
		description,
		answer,
	)

	if _, err := stmt.Exec(); err != nil {
		return "", fmt.Errorf("failed to CreateQuestion: %w", err)
	}

	return createdID, nil
}

func (c *Client) UpdateQuestion(req models.Question) error {
	s := c.GetSession()

	stmt := s.Update("question").SetMap(map[string]interface{}{
		"id":          req.ID,
		"idx":         req.Idx,
		"theme_id":    req.ThemeID,
		"name":        req.Name,
		"description": req.Description,
		"answer":      req.Answer,
		"updated_at":  float64(time.Now().Unix()),
	}).Where("id = ?", req.ID)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to UpdateQuestion: %w", err)
	}

	return nil
}

func (c *Client) DeleteQuestion(id string) error {
	s := c.GetSession()

	stmt := s.DeleteFrom("question").Where("id = ?", id)

	if _, err := stmt.Exec(); err != nil {
		return fmt.Errorf("failed to DeleteQuestion: %w", err)
	}

	return nil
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
		return nil, fmt.Errorf("failed to get students by email: %w", err)
	}

	return &student, nil
}
