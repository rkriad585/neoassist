package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileSafelyReplacesExistingContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writeFileSafely(path, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "new" {
		t.Fatalf("expected file contents to be replaced, got %q", string(contents))
	}
}
