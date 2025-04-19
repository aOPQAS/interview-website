package activity

import "github.com/BackendTigr/Backend2/internal/deps"

type ActivityService struct {
	deps *deps.Deps
}

func New(deps *deps.Deps) *ActivityService {
	return &ActivityService{
		deps: deps,
	}
}

// todo

// ! как работает вся система наград?

func (s *ActivityService) ClaimDailyReward(studentID string, amountExperience int) error {
	// .............

	return nil
}
