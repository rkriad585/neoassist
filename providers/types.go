package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Settings struct {
	Provider        string
	Model           string
	BaseURL         string
	APIKey          string
	APIKeyEnv       string
	SystemPrompt    string
	Temperature     float64
	MaxOutputTokens int
	Timeout         time.Duration
}

type Request struct {
	Prompt          string
	SystemPrompt    string
	Temperature     float64
	MaxOutputTokens int
}

type Response struct {
	Provider string
	Model    string
	Text     string
	Raw      json.RawMessage
}

type Provider interface {
	Name() string
	Generate(ctx context.Context, request Request) (Response, error)
}

func httpClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return &http.Client{Timeout: timeout}
}

func postJSON(ctx context.Context, client *http.Client, url string, headers map[string]string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		if value != "" {
			req.Header.Set(key, value)
		}
	}

	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("perform request: %w", err)
	}
	defer response.Body.Close()

	contents, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("provider request failed with status %d: %s", response.StatusCode, truncateForError(string(contents)))
	}

	return contents, nil
}

func truncateForError(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 280 {
		return value
	}
	return value[:280] + "..."
}
