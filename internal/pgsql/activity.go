package pgsql

import "fmt"

type referallDataResponse struct {
	ReferallLink   string `db:"referall_link"`
	ReferallClicks int    `db:"referall_clicks"`
}

// raw sql - сырые sql запросы -- squirell // dbr <- squirell

// ORM - object relational mapping -- GORM

func (c *Client) GetReferallData(studentID string) (string, int, error) {
	s := c.GetSession()

	var resp referallDataResponse

	stmt := s.SelectBySql(`SELECT referall_link, referall_clicks FROM student WHERE id = ?`, studentID)

	if err := stmt.LoadOne(&resp); err != nil {
		return resp.ReferallLink, resp.ReferallClicks, fmt.Errorf("failed to GetReferallData: %w", err)
	}

	return resp.ReferallLink, resp.ReferallClicks, nil
}

type projectDataResponse struct {
	CompletedProjectCount int `db:"completed_project_count"`
}

func (c *Client) GetProjectData(studentID string) (int, error) {
	s := c.GetSession()

	var resp projectDataResponse

	stmt := s.SelectBySql(`SELECT completed_project_count FROM student WHERE id = ?`, studentID)

	if err := stmt.LoadOne(&resp); err != nil {
		return resp.CompletedProjectCount, fmt.Errorf("failed to GetProjectData: %w", err)
	}

	return resp.CompletedProjectCount, nil

}

type questDataResponse struct {
	CheckQuest          string `db:"check_quest"`
	CompletedQuestCount int    `db:"completed_quest_count"`
}

func (c *Client) GetQuestData(studentID string) (string, int, error) {
	s := c.GetSession()

	var resp questDataResponse

	stmt := s.SelectBySql(`SELECT check_quest, completed_quest_count FROM student WHERE id = ?`, studentID)

	if err := stmt.LoadOne(&resp); err != nil {
		return resp.CheckQuest, resp.CompletedQuestCount, fmt.Errorf("failed to GetQuestData: %w", err)
	}

	return resp.CheckQuest, resp.CompletedQuestCount, nil
}

type testDataResponse struct {
	CompletedTestCount int `db:"completed_test_count"`
}

func (c *Client) GetTestData(studentID string) (int, error) {
	s := c.GetSession()

	var resp testDataResponse

	stmt := s.SelectBySql(`SELECT completed_test_count FROM student WHERE id = ?`, studentID)

	if err := stmt.LoadOne(&resp); err != nil {
		return resp.CompletedTestCount, fmt.Errorf("failed to GetTestData: %w", err)
	}

	return resp.CompletedTestCount, nil
}

type quizDataResponce struct {
	CheckQuiz          string `db:"check_quest"`
	CompletedQuizCount int    `db:"completed_quiz_count"`
}

func (c *Client) GetQuizData(studentID string) (string, int, error) {
	s := c.GetSession()

	var resp quizDataResponce

	stmt := s.SelectBySql(`SELECT completed_quiz_count FROM student WHERE id = ?`, studentID)

	if err := stmt.LoadOne(&resp); err != nil {
		return resp.CheckQuiz, resp.CompletedQuizCount, fmt.Errorf("failed to getQuizData: %w", err)
	}

	return resp.CheckQuiz, resp.CompletedQuizCount, nil
}
