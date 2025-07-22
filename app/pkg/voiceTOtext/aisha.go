package voicetotext

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"log/slog"

	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/model"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
	cfg        *config.Config
}

func NewClient(apiKey string, logger *slog.Logger, cfg *config.Config) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		logger:     logger,
		cfg:        cfg,
	}
}

// isURL checks if the path is a URL
func isURL(path string) bool {
	u, err := url.Parse(path)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func (c *Client) TranscribeAudio(audioPath string, language string, hasDiarization bool) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	var fileReader io.ReadCloser
	var fileName string

	if isURL(audioPath) {
		// Download from URL
		resp, err := http.Get(audioPath)
		if err != nil {
			return "", fmt.Errorf("failed to download audio from URL: %w", err)
		}
		defer resp.Body.Close()
		fileReader = io.NopCloser(resp.Body)
		fileName = filepath.Base(resp.Request.URL.Path) // get filename from URL path
	} else {
		// Open local file
		file, err := os.Open(audioPath)
		if err != nil {
			return "", fmt.Errorf("failed to open local audio file: %w", err)
		}
		defer file.Close()
		fileReader = file
		fileName = filepath.Base(audioPath)
	}

	part, err := writer.CreateFormFile("audio", fileName)
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = io.Copy(part, fileReader)
	if err != nil {
		return "", fmt.Errorf("failed to copy audio data: %w", err)
	}

	if language != "" {
		writer.WriteField("language", language)
	}
	writer.WriteField("has_offsets", "false")
	writer.WriteField("has_diarization", fmt.Sprintf("%t", hasDiarization))

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close writer: %w", err)
	}
	fmt.Println("come 89")

	req, err := http.NewRequest("POST", c.cfg.Aisha.ApiUrl, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("x-api-key", c.cfg.Aisha.ApiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("STT API request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var errResp model.STTErrorResponse
		if err := json.Unmarshal(bodyBytes, &errResp); err != nil {
			return "", fmt.Errorf("STT API error %d: %s", resp.StatusCode, string(bodyBytes))
		}
		return "", fmt.Errorf("STT API returned error: %s", errResp.Message)
	}

	var sttResp model.STTResponse
	if err := json.Unmarshal(bodyBytes, &sttResp); err != nil {
		return "", fmt.Errorf("failed to decode STT response: %w", err)
	}

	fmt.Println("come 95")

	return sttResp.Transcript, nil
}
