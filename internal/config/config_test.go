package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectConfigAndOutputPathsUseNeoStoreLayout(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	configDir, err := ResolveConfigDir("sample")
	if err != nil {
		t.Fatal(err)
	}
	expectedConfigDir := filepath.Join(home, ".config", "neostore", "sample")
	if configDir != expectedConfigDir {
		t.Fatalf("expected config dir %q, got %q", expectedConfigDir, configDir)
	}

	configFile, err := ResolveConfigFile("sample", "config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if configFile != filepath.Join(expectedConfigDir, "config.toml") {
		t.Fatalf("expected config file under config dir, got %q", configFile)
	}

	outputDir, err := ResolveOutputDir("sample")
	if err != nil {
		t.Fatal(err)
	}
	expectedOutputDir := filepath.Join(home, "Downloads", "neostore", "sample")
	if outputDir != expectedOutputDir {
		t.Fatalf("expected output dir %q, got %q", expectedOutputDir, outputDir)
	}
}

func TestLoadWithPathCreatesAndPersistsTOMLConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	cfg, err := LoadWithPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConfigPath != path {
		t.Fatalf("expected config path %q, got %q", path, cfg.ConfigPath)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected config.toml to be created: %v", err)
	}

	cfg.ActiveProfile = "work"
	cfg.Profiles["work"] = Profile{
		DefaultShell: "bash",
		Theme:        "matrix",
		DatabasePath: filepath.Join(cfg.BaseDir, "work.db"),
		AI: AISettings{
			Provider:  "openai",
			Model:     "gpt-5.2",
			APIKeyEnv: "OPENAI_API_KEY",
		},
	}
	cfg.RefreshDefaults()
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded, err := LoadWithPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ActiveProfile != "work" {
		t.Fatalf("expected active profile to reload, got %q", reloaded.ActiveProfile)
	}
	if reloaded.ActiveAI().Provider != "openai" {
		t.Fatalf("expected openai provider, got %q", reloaded.ActiveAI().Provider)
	}
}
