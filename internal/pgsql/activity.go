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
