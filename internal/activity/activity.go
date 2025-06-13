package activity

import (
	"fmt"
	"time"

	"github.com/BackendTigr/Backend2/internal/deps"
)

type ActivityService struct {
	deps             *deps.Deps
	lastWeekendClaim map[string]time.Time
	lastDayClaim     map[string]time.Time
}

func New(deps *deps.Deps) *ActivityService {
	return &ActivityService{
		deps:             deps,
		lastWeekendClaim: make(map[string]time.Time),
		lastDayClaim:     make(map[string]time.Time),
	}
}

// todo

// ! как работает вся система наград?

func (s *ActivityService) ClaimDailyReward(studentID string, amountExperience int) error {
	now := time.Now()

	last := s.lastDayClaim[studentID]

	if last.Year() == now.Year() && last.Month() == now.Month() && last.Day() == now.Day() {
		return fmt.Errorf("The daily reward has already been received")
	}

	s.lastDayClaim[studentID] = now

	fmt.Printf("%s got %d experience for Daily Reward\n", studentID, amountExperience)

	return nil
}

func (s *ActivityService) ClaimWeekendReward(studentID string, amountExperience int) error {
	now := time.Now()
	day := now.Weekday()

	if day != time.Saturday && day != time.Sunday {
		return fmt.Errorf("It's not a day off")
	}

	last := s.lastWeekendClaim[studentID]

	if last.Year() == now.Year() && last.Month() == now.Month() && last.Day() == now.Day() {
		return fmt.Errorf("The reward for the day off has already been received")
	}

	s.lastWeekendClaim[studentID] = now
	fmt.Printf("%s got %d experience for WeekendReward\n", studentID, amountExperience)
	return nil
}

func (s *ActivityService) ClaimReferallReward(studentID string, amountExperience int) error {
	query := `
		SELECT referall_link, referall_clicks
		FROM student
		WHERE id = $1
	`
	var referallLink string
	var referallClicks int

	err := s.deps.PG.GetSession().QueryRow(query, studentID).Scan(&referallLink, &referallClicks)
	if err != nil {
		return err
	}
	if referallLink == "" {
		return fmt.Errorf("student %s does not have a referral link", studentID)
	}

	if referallClicks < 1 {
		return fmt.Errorf("student %s has no referrals", studentID)
	} else if referallClicks > 0 {
		fmt.Printf("%s received %d experience for Referral Reward\n", studentID, amountExperience)
	}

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
