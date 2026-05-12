package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type OllamaProvider struct {
	settings Settings
}

func NewOllama(settings Settings) (*OllamaProvider, error) {
	if strings.TrimSpace(settings.Model) == "" {
		return nil, fmt.Errorf("Ollama model is required")
	}
	if strings.TrimSpace(settings.BaseURL) == "" {
		return nil, fmt.Errorf("Ollama base URL is required")
	}
	return &OllamaProvider{settings: settings}, nil
}

func (p *OllamaProvider) Name() string {
	return "ollama"
}

func (p *OllamaProvider) Generate(ctx context.Context, request Request) (Response, error) {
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

	payload := struct {
		Model   string `json:"model"`
		Prompt  string `json:"prompt"`
		System  string `json:"system,omitempty"`
		Stream  bool   `json:"stream"`
		Options struct {
			Temperature float64 `json:"temperature,omitempty"`
			NumPredict  int     `json:"num_predict,omitempty"`
		} `json:"options,omitempty"`
	}{
		Model:  p.settings.Model,
		Prompt: request.Prompt,
		System: systemPrompt,
		Stream: false,
	}
	payload.Options.Temperature = temperature
	payload.Options.NumPredict = maxTokens

	url := strings.TrimRight(p.settings.BaseURL, "/")
	if !strings.HasSuffix(url, "/generate") {
		url += "/generate"
	}
	raw, err := postJSON(ctx, httpClient(p.settings.Timeout), url, nil, payload)
	if err != nil {
		return Response{}, err
	}

	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Response{}, fmt.Errorf("decode Ollama response: %w", err)
	}
	if strings.TrimSpace(parsed.Response) == "" {
		return Response{}, fmt.Errorf("Ollama returned no text output")
	}

	return Response{
		Provider: "ollama",
		Model:    p.settings.Model,
		Text:     strings.TrimSpace(parsed.Response),
		Raw:      raw,
	}, nil
}
