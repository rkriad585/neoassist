package profile

import (
	"path/filepath"
	"testing"

	"neoassist/internal/config"
)

func TestSaveAndUseProfile(t *testing.T) {
	cfg := &config.Config{
		BaseDir:         t.TempDir(),
		ConfigPath:      filepath.Join(t.TempDir(), "config.json"),
		DefaultShell:    "powershell",
		Theme:           "neo-sunrise",
		DatabasePath:    filepath.Join(t.TempDir(), "neoassist.db"),
		ActiveProfile:   "default",
		SuggestionLimit: 8,
		AI: config.AISettings{
			Provider:        "gemini",
			Model:           "gemini-2.5-flash",
			APIKeyEnv:       "NEORWC_GEMINI_KEY",
			BaseURL:         "https://generativelanguage.googleapis.com/v1beta",
			Temperature:     0.2,
			MaxOutputTokens: 900,
			TimeoutSeconds:  45,
		},
		Profiles: map[string]config.Profile{
			"default": {DefaultShell: "powershell", Theme: "neo-sunrise"},
		},
	}
	cfg.RefreshDefaults()
	service := NewService(cfg)

	if err := service.Save("work", UpdateInput{DefaultShell: "bash", Provider: "openai", APIKeyEnv: "OPENAI_API_KEY"}); err != nil {
		t.Fatal(err)
	}
	if err := service.Use("work"); err != nil {
		t.Fatal(err)
	}

	summary, err := service.Show("work")
	if err != nil {
		t.Fatal(err)
	}
	if !summary.Active {
		t.Fatal("expected work profile to be active")
	}
	if summary.Provider != "openai" {
		t.Fatalf("expected openai provider, got %q", summary.Provider)
	}
}
