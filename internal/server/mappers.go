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

func UpdateMentorRequestToDomain(req updateMentorRequest) models.Mentor {
	return models.Mentor{
		ID:              req.ID,
		Name:            req.Name,
		Lastname:        req.Lastname,
		ImageURL:        req.ImageURL,
		Occupation:      req.Occupation,
		CompanyName:     req.CompanyName,
		Grade:           req.Grade,
		Experience:      req.Experience,
		Description:     req.Description,
		Skills:          req.Skills,
		Services:        req.Services,
		PriceForService: req.PriceForService,
		CreatedAt:       req.CreatedAt,
		UpdatedAt:       float64(time.Now().Unix()),
	}
}

func UpdateCourseRequestToDomain(req updateCourseRequest) models.Course {
	return models.Course{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		CoursePrice: req.CoursePrice,
	}
}

func UpdateChapterRequestToDomain(req updateChapterRequest) models.Chapter {
	return models.Chapter{
		ID:          req.ID,
		Idx:         req.Idx,
		CourseID:    req.CourseID,
		Name:        req.Name,
		Description: req.Description,
	}
}

func UpdateThemeRequestToDomain(req updateThemeRequest) models.Theme {
	return models.Theme{
		ID:          req.ID,
		Idx:         req.Idx,
		ChapterID:   req.ChapterID,
		Name:        req.Name,
		Description: req.Description,
	}
}

func UpdateQuestionRequestToDomain(req updateQuestionRequest) models.Question {
	return models.Question{
		ID:          req.ID,
		Idx:         req.Idx,
		ThemeID:     req.ThemeID,
		Name:        req.Name,
		Description: req.Description,
		Answer:      req.Answer,
	}
}
