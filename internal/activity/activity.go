package activity

import (
	"fmt"
	"time"

	"github.com/BackendTigr/Backend2/internal/deps"
	"github.com/BackendTigr/Backend2/pkg/log"
	"go.uber.org/zap"
)

type ActivityService struct {
	deps             *deps.Deps // dependencies - зависимости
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

	fmt.Printf("%s got %d experience for Daily Reward\n", studentID, amountExperience) // todo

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

	log.Info("WeekendReward", zap.String("info", fmt.Sprintf("%s got %d experience for WeekendReward\n", studentID, amountExperience)))
	// prometheus
	// grafana
	return nil
}

func (s *ActivityService) ClaimReferallReward(studentID string, amountExperience int) error {
	referallLink, referallClicks, err := s.deps.PG.GetReferallData(studentID)
	if err != nil {
		return err
	}

	if referallLink == "" {
		return fmt.Errorf("student %s does not have a referral link", studentID)
	}

	if referallClicks < 1 {
		return fmt.Errorf("student %s has no referrals", studentID)
	} else if referallClicks > 0 {
		fmt.Printf("%s received %d experience for Referral Reward\n", studentID, amountExperience) // todo
	}

	return nil
}

func (s *ActivityService) ClaimProjectReward(studentID string, amountExperience int) error {
	completedProjectCount, err := s.deps.PG.GetProjectData(studentID)
	if err != nil {
		return err
	}

	if completedProjectCount < 1 {
		return fmt.Errorf("student %s has not completed any projects", studentID)
	} else if completedProjectCount > 0 {
		fmt.Printf("%s received %d experience for Project Reward\n", studentID, amountExperience)
	}

	return nil
}

func (s *ActivityService) ClaimQuestReward(studentID string, amountExperience int) error {
	checkQuest, completedQuestCount, err := s.deps.PG.GetQuestData(studentID)
	if err != nil {
		return err
	}

	if checkQuest == "" {
		return fmt.Errorf("Student %s has not opened any quests yet", studentID)
	}

	if completedQuestCount < 1 {
		return fmt.Errorf("student %s has not completed any quests", studentID)
	} else if completedQuestCount > 0 {
		fmt.Printf("%s received %d experience for Quest Reward\n", studentID, amountExperience)
	}

	return nil
}

func (s *ActivityService) ClaimQuizReward(studentID string, amountExperience int) error {
	checkQuiz, CompletedQuizCount, err := s.deps.PG.GetQuizData(studentID)
	if err != nil {
		return err
	}

	if checkQuiz == "" {
		return fmt.Errorf("Student %s has not opened any quizs yet", studentID)
	}

	if CompletedQuizCount < 1 {
		return fmt.Errorf("student %s has not completed any quizs", studentID)
	} else if CompletedQuizCount > 0 {
		fmt.Printf("%s received %d experience for Quiz Reward\n", studentID, amountExperience)
	}

	return nil
}

func (s *ActivityService) ClaimTestReward(studentID string, amountExperience int) error {
	completedTestCount, err := s.deps.PG.GetTestData(studentID)
	if err != nil {
		return err
	}

	if completedTestCount < 1 {
		return fmt.Errorf("student %s has not completed any tests", studentID)
	} else if completedTestCount > 0 {
		fmt.Printf("%s received %d experience for Test Reward\n", studentID, amountExperience)
	}

	return nil
}
