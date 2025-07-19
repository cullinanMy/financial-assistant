package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gitlab.yurtal.tech/company/hisobai/internal/config"
)

type GeminiClient struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewGeminiClient(apiKey string, httpClient *http.Client) *GeminiClient {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &GeminiClient{
		httpClient: httpClient,
		baseURL:    "https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent",
		apiKey:     apiKey,
	}
}

func NewGeminiClientFromConfig(cfg *config.Config) *GeminiClient {
	return NewGeminiClient(cfg.Gemini.ApiKey, nil)
}

type QueryRequest struct {
	Contents []struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"contents"`
}

type QueryResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

type DebtEntry struct {
	Date        string
	Name        string
	Amount      float64
	Currency    string
	DueDate     string
	Description string
}

func (c *GeminiClient) Query(ctx context.Context, prompt string) ([]DebtEntry, error) {
	req := QueryRequest{
		Contents: []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		}{
			{
				Parts: []struct {
					Text string `json:"text"`
				}{
					{Text: prompt},
				},
			},
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gemini api returned status %d: %s", resp.StatusCode, string(body))
	}

	var response QueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Candidates) == 0 || len(response.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from gemini api")
	}

	// Get the response text
	text := response.Candidates[0].Content.Parts[0].Text

	// Parse the text response into DebtEntry structs
	entries, err := parseDebtEntries(text)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return entries, nil
}

// parseDebtEntries converts the text response into DebtEntry structs
func parseDebtEntries(text string) ([]DebtEntry, error) {
	// Split the text into individual entries
	entriesText := strings.Split(text, "\n\n")

	entries := make([]DebtEntry, 0)

	for _, entryText := range entriesText {
		// Parse each entry using regex to extract fields
		entry := DebtEntry{}

		// Example regex patterns - adjust these based on your actual text format
		dateRegex := regexp.MustCompile(`Date:\s*(.+)`)
		nameRegex := regexp.MustCompile(`Name:\s*(.+)`)
		amountRegex := regexp.MustCompile(`Amount:\s*(\d+(?:\.\d+)?)`)
		currencyRegex := regexp.MustCompile(`Currency:\s*(.+)`)
		dueDateRegex := regexp.MustCompile(`Due Date:\s*(.+)`)
		descRegex := regexp.MustCompile(`Description:\s*(.+)`)

		// Extract values using regex
		if dateMatch := dateRegex.FindStringSubmatch(entryText); len(dateMatch) > 1 {
			entry.Date = dateMatch[1]
		}
		if nameMatch := nameRegex.FindStringSubmatch(entryText); len(nameMatch) > 1 {
			entry.Name = nameMatch[1]
		}
		if amountMatch := amountRegex.FindStringSubmatch(entryText); len(amountMatch) > 1 {
			amount, err := strconv.ParseFloat(amountMatch[1], 64)
			if err == nil {
				entry.Amount = amount
			}
		}
		if currencyMatch := currencyRegex.FindStringSubmatch(entryText); len(currencyMatch) > 1 {
			entry.Currency = currencyMatch[1]
		}
		if dueDateMatch := dueDateRegex.FindStringSubmatch(entryText); len(dueDateMatch) > 1 {
			entry.DueDate = dueDateMatch[1]
		}
		if descMatch := descRegex.FindStringSubmatch(entryText); len(descMatch) > 1 {
			entry.Description = descMatch[1]
		}

		// Only add the entry if we have at least some required fields
		if entry.Name != "" && entry.Amount > 0 {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

func (c *GeminiClient) SetTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}
