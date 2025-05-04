package mappers

import (
	"time"

	handler "github.com/BackendTigr/Backend2/internal/server/handlers"
	"github.com/BackendTigr/Backend2/pkg/models"
)

func updateStudentRequestToStudentDomain(req handler.UpdateStudentRequest) models.Student {
	return models.Student{
		ID:             req.ID,
		Name:           req.Name,
		Lastname:       req.Lastname,
		Level:          req.Level,
		Experience:     req.Experience,
		IsSubscribed:   req.IsSubscribed,
		SubscribedTime: req.SubscribedTime,
		UpdatedAt:      float64(time.Now().Unix()),
	}
}
