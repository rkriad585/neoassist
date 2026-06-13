package providers

import (
	"fmt"
	"strings"
)

func New(settings Settings) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(settings.Provider)) {
	case "gemini":
		return NewGemini(settings)
	case "openai":
		return NewOpenAI(settings)
	case "openai-compatible":
		return NewOpenAICompatible(settings)
	case "ollama":
		return NewOllama(settings)
	default:
		return nil, fmt.Errorf("unsupported AI provider %q", settings.Provider)
	}
}
