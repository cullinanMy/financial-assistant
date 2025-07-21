package voicetotext

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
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

func (c *Client) TranscribeAudio(audioPath string, language string, hasDiarization bool) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	fmt.Println(language)
	file, err := os.Open(audioPath)
	if err != nil {
		return "", fmt.Errorf("aishastt: failed to open audio file: %w", err)
	}
	defer file.Close()
	part, err := writer.CreateFormFile("audio", filepath.Base(audioPath))
	if err != nil {
		return "", fmt.Errorf("aishastt: failed to create form file: %w", err)
	}
	_, err = io.Copy(part, file)
	if err != nil {
		return "", fmt.Errorf("aishastt: failed to copy audio data to form: %w", err)
	}

	if language != "" {
		if err := writer.WriteField("language", language); err != nil {
			return "", fmt.Errorf("aishastt: failed to write language field: %w", err)
		}
	}

	if err := writer.WriteField("has_offsets", "false"); err != nil {
		return "", fmt.Errorf("aishastt: failed to write has_offsets field: %w", err)
	}

	if err := writer.WriteField("has_diarization", fmt.Sprintf("%t", hasDiarization)); err != nil {
		return "", fmt.Errorf("aishastt: failed to write has_diarization field: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("aishastt: failed to close multipart writer: %w", err)
	}

	c.logger.Info("Sending transcription request", "file_size", body.Len())

	req, err := http.NewRequest("POST", c.cfg.Aisha.ApiUrl, body)
	if err != nil {
		return "", fmt.Errorf("aishastt: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("x-api-key", c.cfg.Aisha.ApiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("aishastt: STT API request failed: %w", err)
	}
	defer resp.Body.Close()

	c.logger.Info("Received response", "status_code", resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	c.logger.Info("Response body", "raw_body", string(bodyBytes))

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var errResp model.STTErrorResponse
		unmarshalErr := json.Unmarshal(bodyBytes, &errResp)
		if unmarshalErr != nil {
			return "", fmt.Errorf("aishastt: STT API request failed with status %d, could not decode error: %s (Raw body: %s)", resp.StatusCode, unmarshalErr, string(bodyBytes))
		}
		return "", fmt.Errorf("aishastt: STT API request failed: %s (code: %d, status: %d)", errResp.Message, errResp.Code, resp.StatusCode)
	}

	var sttResp model.STTResponse
	if err := json.Unmarshal(bodyBytes, &sttResp); err != nil {
		return "", fmt.Errorf("aishastt: failed to decode successful STT response: %w", err)
	}

	if sttResp.Transcript == "" {
		c.logger.Warn("Empty transcription received")
	}
	return sttResp.Transcript, nil
}
