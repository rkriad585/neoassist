package ai

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"neoassist/internal/app/help"
	"neoassist/internal/app/logs"
	"neoassist/internal/app/suggest"
	"neoassist/internal/config"
	"neoassist/providers"
)

type Status struct {
	Provider      string
	Model         string
	BaseURL       string
	APIKeyEnv     string
	APIKeyPresent bool
	Timeout       time.Duration
}

type Service struct {
	settings config.AISettings
}

func NewService(settings config.AISettings) *Service {
	return &Service{settings: settings}
}

func (s *Service) Status() Status {
	_, found := s.lookupAPIKey()
	return Status{
		Provider:      s.settings.Provider,
		Model:         s.settings.Model,
		BaseURL:       s.settings.BaseURL,
		APIKeyEnv:     s.settings.APIKeyEnv,
		APIKeyPresent: found,
		Timeout:       time.Duration(s.settings.TimeoutSeconds) * time.Second,
	}
}

func (s *Service) Ask(ctx context.Context, prompt string) (providers.Response, error) {
	return s.generate(ctx, prompt, "")
}

func (s *Service) ExpandHelp(ctx context.Context, query string, response help.Response) (providers.Response, error) {
	prompt := fmt.Sprintf(
		"User topic: %s\n\nDeterministic summary: %s\n\nKey points:\n- %s\n\nSuggested commands:\n- %s\n\nProvide a concise operator-focused explanation with practical cautions and a short next-step checklist.",
		query,
		response.Summary,
		strings.Join(response.KeyPoints, "\n- "),
		strings.Join(response.SuggestedCommands, "\n- "),
	)
	system := "You are NeoAssist's AI command coach. Expand terminal guidance without becoming vague or overly long."
	return s.generate(ctx, prompt, system)
}

func (s *Service) ExplainLogs(ctx context.Context, report logs.Report) (providers.Response, error) {
	lines := make([]string, 0, len(report.RepeatedSignals))
	for _, signal := range report.RepeatedSignals {
		lines = append(lines, fmt.Sprintf("- %s (count=%d)", signal.Text, signal.Count))
	}
	issues := make([]string, 0, len(report.Issues))
	for _, issue := range report.Issues {
		issues = append(issues, fmt.Sprintf("- %s: %s", issue.Title, issue.Summary))
	}
	prompt := fmt.Sprintf(
		"Log source: %s\n\nStats: total=%d errors=%d warnings=%d info=%d debug=%d\n\nDetected issues:\n%s\n\nRepeated signals:\n%s\n\nRecommendations:\n- %s\n\nGive a concise root-cause analysis, call out the most probable fix order, and mention what evidence in the logs supports your conclusion.",
		report.Source,
		report.Stats.TotalLines,
		report.Stats.ErrorLines,
		report.Stats.WarningLines,
		report.Stats.InfoLines,
		report.Stats.DebugLines,
		fallbackList(issues, "- none"),
		fallbackList(lines, "- none"),
		strings.Join(report.Recommendations, "\n- "),
	)
	system := "You are NeoAssist's AI log analyst. Be precise, avoid invented facts, and prioritize actionable remediation."
	return s.generate(ctx, prompt, system)
}

func (s *Service) SuggestCommands(ctx context.Context, query string, items []suggest.Suggestion) (providers.Response, error) {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, fmt.Sprintf("- [%s] %s | %s | %s", item.Type, item.Command, item.Detail, item.Reason))
	}
	prompt := fmt.Sprintf(
		"Developer goal: %s\n\nDeterministic suggestions:\n%s\n\nProduce a short command plan with the best option first, include when to use each candidate, and warn if any command seems risky.",
		query,
		fallbackList(lines, "- none"),
	)
	system := "You are NeoAssist's AI command planner. Keep the answer tight and operational."
	return s.generate(ctx, prompt, system)
}

func (s *Service) generate(ctx context.Context, prompt, system string) (providers.Response, error) {
	providerInstance, err := s.provider()
	if err != nil {
		return providers.Response{}, err
	}
	return providerInstance.Generate(ctx, providers.Request{
		Prompt:          prompt,
		SystemPrompt:    firstNonEmpty(system, s.settings.SystemPrompt),
		Temperature:     s.settings.Temperature,
		MaxOutputTokens: s.settings.MaxOutputTokens,
	})
}

func (s *Service) provider() (providers.Provider, error) {
	apiKey, _ := s.lookupAPIKey()
	return providers.New(providers.Settings{
		Provider:        s.settings.Provider,
		Model:           s.settings.Model,
		BaseURL:         s.settings.BaseURL,
		APIKey:          apiKey,
		APIKeyEnv:       s.settings.APIKeyEnv,
		SystemPrompt:    s.settings.SystemPrompt,
		Temperature:     s.settings.Temperature,
		MaxOutputTokens: s.settings.MaxOutputTokens,
		Timeout:         time.Duration(s.settings.TimeoutSeconds) * time.Second,
	})
}

func (s *Service) lookupAPIKey() (string, bool) {
	for _, name := range apiKeyEnvCandidates(s.settings.Provider, s.settings.APIKeyEnv) {
		value, ok := os.LookupEnv(name)
		if ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value), true
		}
	}
	return "", false
}

func apiKeyEnvCandidates(provider, configured string) []string {
	candidates := []string{"NEOASSIST_AI_API_KEY", configured}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "gemini":
		candidates = append(candidates, "NEORWC_GEMINI_KEY", "GEMINI_API_KEY")
	case "openai", "openai-compatible":
		candidates = append(candidates, "OPENAI_API_KEY")
	}
	return compactEnvNames(candidates)
}

func compactEnvNames(values []string) []string {
	items := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToUpper(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	return items
}

func fallbackList(items []string, fallback string) string {
	if len(items) == 0 {
		return fallback
	}
	return strings.Join(items, "\n")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
