package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"gitlab.yurtal.tech/company/hisobai/internal/model"

	"net/http"
	"net/url"
	"os"
	"io"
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
		"gemini-2.5-pro",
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

    var filePathToUpload string
    var cleanup func()
    defer func() {
        if cleanup != nil {
            cleanup()
        }
    }()

    if isURL(audioPath) {
        // --- STEP 1: Download the audio from the URL to a temporary local file.
        resp, err := http.Get(audioPath)
        if err != nil {
            return nil, fmt.Errorf("failed to download audio from URL: %w", err)
        }
        defer resp.Body.Close()

        // Create a temporary file to store the downloaded audio.
        tempFile, err := os.CreateTemp("", "gemini-audio-*.mp3")
        if err != nil {
            return nil, fmt.Errorf("failed to create temporary file: %w", err)
        }
        defer tempFile.Close()

        // Now, copy the downloaded data into the temporary file.
        if _, err := io.Copy(tempFile, resp.Body); err != nil {
            return nil, fmt.Errorf("failed to save downloaded audio: %w", err)
        }

        // The path to upload is our new temporary file's path.
        filePathToUpload = tempFile.Name()

        // Set up the cleanup function to remove the temporary file.
        cleanup = func() {
            os.Remove(filePathToUpload)
        }

    } else {
        // --- STEP 2: Handle local file paths directly.
        // No need to create a temporary file; just use the original path.
        filePathToUpload = audioPath
    }

    // Now, upload the file using the correct local path, which is valid in both cases.
    uploadedFile, err := c.client.Files.UploadFromPath(
        ctx,
        filePathToUpload,
        nil,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to upload audio file: %w", err)
    }
    if uploadedFile == nil {
        return nil, fmt.Errorf("uploaded file is nil")
    }

    // --- The rest of your code remains largely the same.
    parts := []*genai.Part{
        genai.NewPartFromText(prompt),
        genai.NewPartFromURI(uploadedFile.URI, uploadedFile.MIMEType),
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

