package server

import "github.com/gofiber/fiber/v2"

// @Summary Get Сourse
// @Tags Course
// @Accept json
// @Produce json
// @Param data body getCourseRequest true "course filter"
// @Success 200 {array} models.Course "response"
// @Router /api/courses [post]
type getCourseRequest struct {
	Name        string `json:"name"`
	CoursePrice int    `json:"course_price"`
}

func (s *Server) GetCourses(c *fiber.Ctx) error {
	var req getCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetCourses(req.Name, req.CoursePrice)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(resp)
}

// @Summary Create Сourses
// @Tags Course
// @Accept json
// @Produce json
// @Param data body CreateCourseRequest true "created course ID"
// @Success 200 {string} models.Course "response"
// @Router /api/courses/create [post]
type createCourseRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	CoursePrice int    `json:"course_price"`
}

func (s *Server) CreateCourse(c *fiber.Ctx) error {
	var req createCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateCourse(req.Name, req.Description, req.ImageURL, req.CoursePrice)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return c.JSON(id)
}

// @Summary Update Сourse
// @Tags Course
// @Accept json
// @Produce json
// @Param data body updateCourseRequest true "Mentor data"
// @Success 200 {string} models.Course "response"
// @Router /api/courses/update [post]
type updateCourseRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	CoursePrice int    `json:"course_price"`
}

func (s *Server) UpdateCourse(c *fiber.Ctx) error {
	var req updateCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateCourse(UpdateCourseRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

// @Summary Delete Сourse
// @Tags Course
// @Accept json
// @Produce json
// @Param data body deleteCourseRequest true "deleted"
// @Success 200 {object} models.Course "response"
// @Router /api/courses/delete [post]
type deleteCourseRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteCourse(c *fiber.Ctx) error {
	var req deleteCourseRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteCourse(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
