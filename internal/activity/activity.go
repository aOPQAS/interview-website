package activity

import (
	"fmt"
	"time"

	"github.com/BackendTigr/Backend2/internal/deps"
)

type ActivityService struct {
	deps              *deps.Deps
	lastWeekendClaim  map[string]time.Time
	lastReferallClaim time.Time
}

func New(deps *deps.Deps) *ActivityService {
	return &ActivityService{
		deps:             deps,
		lastWeekendClaim: make(map[string]time.Time),
	}
}

// todo

// ! как работает вся система наград?

func (s *ActivityService) ClaimDailyReward(studentID string, amountExperience int) error {
	return nil
}

func (s *ActivityService) ClaimWeekendReward(studentID string, amountExperience int) error {
	now := time.Now()
	day := now.Weekday()

	if day != time.Saturday && day != time.Sunday {
		return fmt.Errorf("сегодня не выходной")
	}

	last := s.lastWeekendClaim[studentID]

	if last.Year() == now.Year() && last.Month() == now.Month() && last.Day() == now.Day() {
		return fmt.Errorf("награда за выходной уже получена")
	}

	s.lastWeekendClaim[studentID] = now
	fmt.Printf("%s получил %d опыта за WeekendReward\n", studentID, amountExperience)
	return nil
}

func (s *ActivityService) ClaimReferallReward(studentID string, amountExperience int) error {
	return nil
}

func (s *ActivityService) ClaimProjectReward(studentID string, amountExperience int) error {
	return nil
}

func (s *ActivityService) ClaimQuestReward(studentID string, amountExperience int) error {
	return nil
}

func (s *ActivityService) ClaimQuizReward(studentID string, amountExperience int) error {
	return nil
}

func (s *ActivityService) ClaimTestReward(studentID string, amountExperience int) error {
	return nil
}
