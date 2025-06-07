package server

import "github.com/gofiber/fiber/v2"

// @Summary Get Mentors
// @Tags mentors
// @Accept json
// @Produce json
// @Param data body getMentorRequest true "mentors filter"
// @Success 200 {array} models.Mentors "response"
// @Router /api/mentors [post]
type getMentorRequest struct {
	Name     string `json:"name"`
	Lastname string `json:"lastname"`
}

func (s *Server) GetMentors(c *fiber.Ctx) error {
	var req getMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	resp, err := s.Deps.PG.GetMentors(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}
	return c.JSON(resp)
}

// @Summary Create Mentors
// @Tags mentors
// @Accept json
// @Produce json
// @Param data body createMentorRequest true "created mentor ID"
// @Success 200 {object} models.Mentors "response"
// @Router /api/mentor/create [post]
type createMentorRequest struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`
}

func (s *Server) CreateMentor(c *fiber.Ctx) error {
	var req createMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	id, err := s.Deps.PG.CreateMentor(req.Name, req.Lastname)
	if err != nil {
		return s.InternalServerError(c, err)
	}
	return c.JSON(id)
}

// @Summary Update Mentors
// @Tags mentors
// @Accept json
// @Produce json
// @Param data body updateMentorRequest true "Mentor data"
// @Success 200 {object} models.Mentors "response"
// @Router /api/mentor/update [post]
type updateMentorRequest struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Lastname string `json:"lastname" db:"lastname"`
	ImageURL string `json:"image_url" db:"image_url"`

	Occupation  string `json:"occupation" db:"occupation"`
	CompanyName string `json:"company_name" db:"company_name"`
	Grade       string `json:"grade" db:"grade"`
	Experience  string `json:"experience" db:"experience"`
	Description string `json:"description" db:"description"`

	Skills   []string `json:"skills" db:"skills"`
	Services []string `json:"services" db:"services"`

	PriceForService int `json:"price_for_service" db:"price_for_service"`

	CreatedAt float64 `json:"created_at" db:"created_at"`
	UpdatedAt float64 `json:"updated_at" db:"updated_at"`
}

func (s *Server) UpdateMentor(c *fiber.Ctx) error {
	var req updateMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.UpdateMentor(UpdateMentorRequestToDomain(req))
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}

// @Summary Delete Mentors
// @Tags mentors
// @Accept json
// @Produce json
// @Param data body deleteMentorRequest true "deleted"
// @Success 200 {object} models.Mentors "response"
// @Router /api/mentor/delete [post]
type deleteMentorRequest struct {
	ID string `json:"id"`
}

func (s *Server) DeleteMentor(c *fiber.Ctx) error {
	var req deleteMentorRequest

	if err := c.BodyParser(&req); err != nil {
		return s.BadRequest(c, err)
	}

	err := s.Deps.PG.DeleteMentor(req.ID)
	if err != nil {
		return s.InternalServerError(c, err)
	}

	return s.ResponseOK(c)
}
