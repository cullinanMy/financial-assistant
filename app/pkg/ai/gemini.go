package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlab.yurtal.tech/company/hisobai/internal/model"

	"google.golang.org/genai"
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

