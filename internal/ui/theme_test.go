package ui

import "testing"

func TestResolveThemeFallsBackToDefault(t *testing.T) {
	theme := ResolveTheme("does-not-exist")
	if theme.Name != defaultThemeName {
		t.Fatalf("expected fallback theme %q, got %q", defaultThemeName, theme.Name)
	}
}

func TestHasThemeRecognizesKnownThemes(t *testing.T) {
	if !HasTheme("matrix") {
		t.Fatal("expected matrix theme to be available")
	}
}
