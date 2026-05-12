package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type OpenAIProvider struct {
	settings Settings
}

func NewOpenAI(settings Settings) (*OpenAIProvider, error) {
	if strings.TrimSpace(settings.APIKey) == "" {
		return nil, fmt.Errorf("OpenAI API key is required in %s", settings.APIKeyEnv)
	}
	if strings.TrimSpace(settings.Model) == "" {
		return nil, fmt.Errorf("OpenAI model is required")
	}
	if strings.TrimSpace(settings.BaseURL) == "" {
		return nil, fmt.Errorf("OpenAI base URL is required")
	}
	return &OpenAIProvider{settings: settings}, nil
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) Generate(ctx context.Context, request Request) (Response, error) {
	systemPrompt := strings.TrimSpace(request.SystemPrompt)
	if systemPrompt == "" {
		systemPrompt = p.settings.SystemPrompt
	}

	maxTokens := request.MaxOutputTokens
	if maxTokens <= 0 {
		maxTokens = p.settings.MaxOutputTokens
	}

	payload := struct {
		Model           string `json:"model"`
		Input           string `json:"input"`
		Instructions    string `json:"instructions,omitempty"`
		MaxOutputTokens int    `json:"max_output_tokens,omitempty"`
	}{
		Model:           p.settings.Model,
		Input:           request.Prompt,
		Instructions:    systemPrompt,
		MaxOutputTokens: maxTokens,
	}

	url := strings.TrimRight(p.settings.BaseURL, "/") + "/responses"
	raw, err := postJSON(ctx, httpClient(p.settings.Timeout), url, map[string]string{
		"Authorization": "Bearer " + p.settings.APIKey,
	}, payload)
	if err != nil {
		return Response{}, err
	}

	var parsed struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("decode OpenAI response: %w", err)
	}

	text := strings.TrimSpace(parsed.OutputText)
	if text == "" {
		chunks := make([]string, 0)
		for _, item := range parsed.Output {
			for _, content := range item.Content {
				if strings.TrimSpace(content.Text) != "" {
					chunks = append(chunks, content.Text)
				}
			}
		}
		text = strings.TrimSpace(strings.Join(chunks, "\n"))
	}
	if text == "" {
		return Response{}, fmt.Errorf("OpenAI returned no text output")
	}

	return Response{
		Provider: "openai",
		Model:    p.settings.Model,
		Text:     text,
		Raw:      raw,
	}, nil
}
