package picture

import (
	"fmt"
	"net/http"
	"strings"
)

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

	prompt := strings.Join(preferences, ", ")

	// request
	reqBody := `{"prompt":"` + prompt + `", "size":` + fmt.Sprintf("%d", size) + `}`

	req, err := http.NewRequest("POST", "https://www.midjourney.com/generate", strings.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	return resp, nil
}

// https://placewaifu.com/image/203

func (s *PictureService) GenerateSimpleAvatar(number int) ([]byte, error) {
	return nil, nil
}
