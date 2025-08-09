package picture

import (
	"fmt"
	"io"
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
	prompt := strings.Join(preferences, ", ")

	reqBody := `{"prompt":"` + prompt + `", "size":` + fmt.Sprintf("%d", size) + `}`

	req, err := http.NewRequest("POST", "https://www.midjourney.com/generate", strings.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.tokenMidjourney)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bad response: %d, %s", resp.StatusCode, string(bodyBytes))
	}

	imageByte, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return imageByte, nil
}

// https://placewaifu.com/image/203
func (s *PictureService) GenerateSimpleAvatar(number int) ([]byte, error) {
	url := fmt.Sprintf("https://placewaifu.com/image/203/%d", number)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("incorrect status: %d", resp.StatusCode)
	}

	imageBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read image: %w", err)
	}

	return imageBytes, nil
}
