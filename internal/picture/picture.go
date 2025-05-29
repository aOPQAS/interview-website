package picture

type PictureService struct {
	tokenMidjourney string
}

func NewPictureService(token string) *PictureService {
	return &PictureService{
		tokenMidjourney: token,
	}
}

func (s *PictureService) GenerateAvatar(preferences []string, size int) ([]byte, error) {
	resp := []byte{}

	// ...

	// url := "........"

	return resp, nil
}
