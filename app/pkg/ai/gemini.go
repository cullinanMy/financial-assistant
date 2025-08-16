package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlab.yurtal.tech/company/hisobai/internal/model"

	"io"
	"net/http"
	"net/url"
	"os"
    // "path/filepath"

	"google.golang.org/genai"
    "strings"
)

type Client struct {
	client *genai.Client
}

func NewClient(apiKey string) (*Client, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}
	return &Client{
		client: client,
	}, nil
}

func (c *Client) RespondGemini(prompt string) (*model.GeminiResponse, error) {
	ctx := context.Background()

	result, err := c.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		[]*genai.Content{genai.NewContentFromText(prompt, genai.RoleUser)},
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	if result == nil || len(result.Candidates) == 0 || result.Candidates[0].Content == nil || len(result.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content candidates or parts found in the Gemini response")
	}

	rawJSONString := result.Text()

	var parsedResponse model.GeminiResponse
	if err := json.Unmarshal([]byte(rawJSONString), &parsedResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON response: %w (raw response: %s)", err, rawJSONString)
	}

	return &parsedResponse, nil
}
func isURL(path string) bool {
	u, err := url.Parse(path)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func (c *Client) RespondToAudioGemini(prompt string, audioPath string) (*model.GeminiResponse, error) {
	ctx := context.Background()

	var audioData []byte
	var err error

	if isURL(audioPath) {
		resp, err := http.Get(audioPath)
		if err != nil {
			return nil, fmt.Errorf("failed to download audio from URL: %w", err)
		}
		defer resp.Body.Close()

		audioData, err = io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read audio data from URL: %w", err)
		}
	} else {
		file, err := os.Open(audioPath)
		if err != nil {
			return nil, fmt.Errorf("failed to open local audio file: %w", err)
		}
		defer file.Close()

		audioData, err = io.ReadAll(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read local audio file: %w", err)
		}
	}
	const mimeType = "audio/ogg"

	if len(audioData) > 15*1024*1024 {
		return nil, fmt.Errorf("audio file too large: %d bytes (max ~15MB)", len(audioData))
	}

	parts := []*genai.Part{
		genai.NewPartFromText(prompt),
		{
			InlineData: &genai.Blob{
				MIMEType: mimeType,
				Data:     audioData,
			},
		},
	}
	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}

	result, err := c.client.Models.GenerateContent(
		ctx,
		"gemini-2.5-pro", 
		contents,
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	fmt.Printf("RAW GEMINI RESPONSE: %+v\n", result)

	if result == nil || len(result.Candidates) == 0 ||
		result.Candidates[0].Content == nil ||
		len(result.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content candidates or parts found in the Gemini response")
	}

	rawJSONString := result.Text()
	if rawJSONString == "" {
		return nil, fmt.Errorf("gemini response text is empty")
	}

	var parsedResponse model.GeminiResponse
	if err := json.Unmarshal([]byte(rawJSONString), &parsedResponse); err != nil {
		cleanRawString := strings.ReplaceAll(rawJSONString, "\n", "")
		cleanRawString = strings.TrimPrefix(cleanRawString, "```json")
		cleanRawString = strings.TrimSuffix(cleanRawString, "```")
		if err := json.Unmarshal([]byte(cleanRawString), &parsedResponse); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %w (raw: %s)", err, cleanRawString)
		}
	}

	return &parsedResponse, nil
}