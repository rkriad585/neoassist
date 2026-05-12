package ui

import (
	"strings"
	"testing"
)

func TestTableCompactsLongMultilineCells(t *testing.T) {
	renderer := NewRenderer("neo-sunrise")
	output := renderer.Table([]string{"Command"}, [][]string{
		{"docker compose up -d\nwith newline " + strings.Repeat("x", 80)},
	})

	if strings.Contains(output, "with newline\n") {
		t.Fatal("expected table cell newlines to be compacted")
	}
	if !strings.Contains(output, "...") {
		t.Fatal("expected long table cell to be truncated with an ellipsis")
	}
}
