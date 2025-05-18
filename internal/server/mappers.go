package server

import (
	"time"

	"github.com/BackendTigr/Backend2/pkg/models"
)

func UpdateStudentRequestToStudentDomain(req updateStudentRequest) models.Student {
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
