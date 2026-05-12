package logs

import (
	"strings"
	"testing"

	"neoassist/internal/app/explain"
)

func TestAnalyzeBuildsStatsAndSignals(t *testing.T) {
	service := NewService(explain.NewService())

	report := service.Analyze("app.log", strings.Join([]string{
		"2026-04-11T10:00:00Z INFO boot complete",
		"2026-04-11T10:00:02Z ERROR failed to connect to postgres",
		"2026-04-11T10:00:03Z ERROR failed to connect to postgres",
		"2026-04-11T10:00:05Z WARN retrying connection",
	}, "\n"))

	if report.Stats.TotalLines != 4 {
		t.Fatalf("expected 4 lines, got %d", report.Stats.TotalLines)
	}
	if report.Stats.ErrorLines != 2 {
		t.Fatalf("expected 2 error lines, got %d", report.Stats.ErrorLines)
	}
	if len(report.RepeatedSignals) == 0 {
		t.Fatal("expected repeated signals")
	}
	if report.RepeatedSignals[0].Count != 2 {
		t.Fatalf("expected top repeated signal count 2, got %d", report.RepeatedSignals[0].Count)
	}
	if report.Stats.FirstTimestamp == "" || report.Stats.LastTimestamp == "" {
		t.Fatal("expected timestamp window to be detected")
	}
}
