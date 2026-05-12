package shell

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseHistoryLineForZsh(t *testing.T) {
	line := ": 1710000000:0;docker compose up -d"
	if got := parseHistoryLine("zsh", line); got != "docker compose up -d" {
		t.Fatalf("unexpected parsed command: %q", got)
	}
}

func TestReplaceManagedBlock(t *testing.T) {
	existing := "# profile\n\n# >>> neoassist >>>\nold\n# <<< neoassist <<<\n"
	updated := replaceManagedBlock(existing, "# >>> neoassist >>>\nnew\n# <<< neoassist <<<")
	if updated == existing {
		t.Fatal("expected managed block to be replaced")
	}
	if updated == "" {
		t.Fatal("expected updated profile content")
	}
}

func TestGenerateBashScript(t *testing.T) {
	service := NewService()
	script, err := service.Generate("bash", "/usr/local/bin/neoassist")
	if err != nil {
		t.Fatal(err)
	}
	if script.Shell != "bash" {
		t.Fatalf("expected bash script, got %q", script.Shell)
	}
	if script.Content == "" {
		t.Fatal("expected shell script content")
	}
}

func TestStatusDetectsManagedBlock(t *testing.T) {
	service := NewService()
	profilePath := filepath.Join(t.TempDir(), "profile.ps1")
	if err := os.WriteFile(profilePath, []byte("# >>> neoassist >>>\nhelper\n# <<< neoassist <<<\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	status, err := service.Status("powershell", profilePath)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Installed {
		t.Fatal("expected managed block to be detected as installed")
	}
}
