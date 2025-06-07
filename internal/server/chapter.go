package server

import "github.com/gofiber/fiber/v2"

// @Summary Get Chapter
// @Tags chapters
// @Accept json
// @Produce json
// @Param data body getChapterRequest true "chapters filter"
// @Success 200 {array} models.Chapters "response"
// @Router /api/chapters [post]
type getChapterRequest struct {
	Idx      string `json:"idx"`
	CourseID string `json:"course_id"`
	Name     string `json:"name"`
}

func (s *Server) GetChapters(c *fiber.Ctx) error {
	var req getChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetChapters(req.Idx, req.CourseID, req.Name)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

// @Summary Create Chapter
// @Tags chapters
// @Accept json
// @Produce json
// @Param data body createChapterRequest true "created chapter ID"
// @Success 200 {object} models.Chapters "response"
// @Router /api/chapters/create [post]
type createChapterRequest struct {
	Idx         string `json:"idx"`
	CourseID    string `json:"course_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) CreateChapter(c *fiber.Ctx) error {
	var req createChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateChapter("", req.Idx, req.CourseID, req.Name, req.Description)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

// @Summary Update Chapter
// @Tags chapters
// @Accept json
// @Produce json
// @Param data body updateChapterRequest true "Chapter data"
// @Success 200 {object} models.Chapters "response"
// @Router /api/chapters/update [post]
type updateChapterRequest struct {
	ID          string `json:"id" db:"id"`
	Idx         string `json:"idx"`
	CourseID    string `json:"course_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) UpdateChapter(c *fiber.Ctx) error {
	var req updateChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateChapter(UpdateChapterRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

// @Summary Delete Chapter
// @Tags chapters
// @Accept json
// @Produce json
// @Param data body deleteChapterRequest true "deleted"
// @Success 200 {object} models.Chapters "response"
// @Router /api/chapters/delete [post]
type deleteChapterRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteChapter(c *fiber.Ctx) error {
	var req deleteChapterRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteChapter(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
