package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GeminiProvider struct {
	settings Settings
}

func NewGemini(settings Settings) (*GeminiProvider, error) {
	if strings.TrimSpace(settings.APIKey) == "" {
		return nil, fmt.Errorf("Gemini API key is required in %s", settings.APIKeyEnv)
	}
	if strings.TrimSpace(settings.Model) == "" {
		return nil, fmt.Errorf("Gemini model is required")
	}
	if strings.TrimSpace(settings.BaseURL) == "" {
		return nil, fmt.Errorf("Gemini base URL is required")
	}
	return &GeminiProvider{settings: settings}, nil
}

func (p *GeminiProvider) Name() string {
	return "gemini"
}

func (p *GeminiProvider) Generate(ctx context.Context, request Request) (Response, error) {
	systemPrompt := strings.TrimSpace(request.SystemPrompt)
	if systemPrompt == "" {
		systemPrompt = p.settings.SystemPrompt
	}

	maxTokens := request.MaxOutputTokens
	if maxTokens <= 0 {
		maxTokens = p.settings.MaxOutputTokens
	}
	temperature := request.Temperature
	if temperature == 0 {
		temperature = p.settings.Temperature
	}

	type part struct {
		Text string `json:"text"`
	}
	type content struct {
		Role  string `json:"role,omitempty"`
		Parts []part `json:"parts"`
	}
	payload := struct {
		SystemInstruction *content  `json:"system_instruction,omitempty"`
		Contents          []content `json:"contents"`
		GenerationConfig  struct {
			Temperature     float64 `json:"temperature,omitempty"`
			MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
		} `json:"generationConfig,omitempty"`
	}{
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: request.Prompt}},
			},
		},
	}
	if systemPrompt != "" {
		payload.SystemInstruction = &content{Parts: []part{{Text: systemPrompt}}}
	}
	payload.GenerationConfig.Temperature = temperature
	payload.GenerationConfig.MaxOutputTokens = maxTokens

	url := strings.TrimRight(p.settings.BaseURL, "/") + "/models/" + p.settings.Model + ":generateContent"
	raw, err := postJSON(ctx, httpClient(p.settings.Timeout), url, map[string]string{
		"x-goog-api-key": p.settings.APIKey,
	}, payload)
	if err != nil {
		return Response{}, err
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("decode Gemini response: %w", err)
	}

	textParts := make([]string, 0)
	for _, candidate := range parsed.Candidates {
		for _, part := range candidate.Content.Parts {
			if strings.TrimSpace(part.Text) != "" {
				textParts = append(textParts, part.Text)
			}
		}
	}
	if len(textParts) == 0 {
		return Response{}, fmt.Errorf("Gemini returned no text output")
	}

	return Response{
		Provider: "gemini",
		Model:    p.settings.Model,
		Text:     strings.TrimSpace(strings.Join(textParts, "\n")),
		Raw:      raw,
	}, nil
}
