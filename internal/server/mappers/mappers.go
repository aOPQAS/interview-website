package server

import (
	"time"

	"github.com/BackendTigr/Backend2/pkg/models"
)

func updateStudentRequestToStudentDomain(req updateStudentRequest) models.Student {
	return models.Student{
		Name:           req.Name,
		Lastname:       req.Lastname,
		Level:          req.Level,
		Experience:     req.Experience,
		IsSubscribed:   req.IsSubscribed,
		SubscribedTime: req.SubscribedTime,
		UpdatedAt:      float64(time.Now().Unix()),
	}
}
