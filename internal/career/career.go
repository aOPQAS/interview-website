package career

type CareerRecommendationsService struct {
	tokenGPT string
}

func NewCareerRecommendationsService(token string) *CareerRecommendationsService {
	return &CareerRecommendationsService{
		tokenGPT: token,
	}
}

// todo: подумать
func (s *CareerRecommendationsService) GetRecommendations(m map[string]string) (map[string]string, error) {

	// ...

	return map[string]string{}, nil
}
