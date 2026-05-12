package logs

import (
	"regexp"
	"sort"
	"strings"

	"neoassist/internal/app/explain"
)

type Stats struct {
	TotalLines     int
	EmptyLines     int
	ErrorLines     int
	WarningLines   int
	InfoLines      int
	DebugLines     int
	FirstTimestamp string
	LastTimestamp  string
}

type Signal struct {
	Text     string
	Count    int
	Category string
}

type Report struct {
	Source          string
	Stats           Stats
	Highlights      []string
	RepeatedSignals []Signal
	Issues          []explain.Issue
	Recommendations []string
}

type Service struct {
	explainer *explain.Service
}

func NewService(explainer *explain.Service) *Service {
	return &Service{explainer: explainer}
}

var (
	timestampPattern = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})?\b`)
	uuidPattern      = regexp.MustCompile(`\b[0-9a-f]{8}-[0-9a-f-]{27,}\b`)
	numberPattern    = regexp.MustCompile(`\b\d{2,}\b`)
)

func (s *Service) Analyze(source, content string) Report {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	stats := Stats{}
	signals := make(map[string]*Signal)
	order := make([]string, 0)

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		stats.TotalLines++
		if line == "" {
			stats.EmptyLines++
			continue
		}

		lower := strings.ToLower(line)
		switch {
		case containsAny(lower, "fatal", "panic", "error", "exception", "traceback", "refused", "denied", "failed"):
			stats.ErrorLines++
		case containsAny(lower, "warn", "warning"):
			stats.WarningLines++
		case containsAny(lower, "info"):
			stats.InfoLines++
		case containsAny(lower, "debug", "trace"):
			stats.DebugLines++
		}

		if match := timestampPattern.FindString(line); match != "" {
			if stats.FirstTimestamp == "" {
				stats.FirstTimestamp = match
			}
			stats.LastTimestamp = match
		}

		if !containsAny(lower, "fatal", "panic", "error", "exception", "traceback", "refused", "denied", "failed", "warn", "warning", "timeout") {
			continue
		}

		key := normalizeSignal(line)
		signal, ok := signals[key]
		if !ok {
			category := "warning"
			if containsAny(lower, "fatal", "panic", "error", "exception", "traceback", "refused", "denied", "failed", "timeout") {
				category = "error"
			}
			signal = &Signal{Text: line, Count: 0, Category: category}
			signals[key] = signal
			order = append(order, key)
		}
		signal.Count++
	}

	repeated := make([]Signal, 0, len(order))
	for _, key := range order {
		repeated = append(repeated, *signals[key])
	}
	sort.SliceStable(repeated, func(i, j int) bool {
		if repeated[i].Count == repeated[j].Count {
			return repeated[i].Text < repeated[j].Text
		}
		return repeated[i].Count > repeated[j].Count
	})
	if len(repeated) > 5 {
		repeated = repeated[:5]
	}

	explainReport := s.explainer.Analyze(source, content)
	recommendations := uniqueRecommendations(explainReport.Issues)
	if len(recommendations) == 0 {
		recommendations = genericRecommendations(stats, repeated)
	}

	return Report{
		Source:          source,
		Stats:           stats,
		Highlights:      explainReport.Highlights,
		RepeatedSignals: repeated,
		Issues:          explainReport.Issues,
		Recommendations: recommendations,
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}

func normalizeSignal(value string) string {
	value = timestampPattern.ReplaceAllString(value, "<ts>")
	value = strings.ToLower(strings.TrimSpace(value))
	value = uuidPattern.ReplaceAllString(value, "<id>")
	value = numberPattern.ReplaceAllString(value, "<n>")
	return value
}

func uniqueRecommendations(issues []explain.Issue) []string {
	seen := make(map[string]struct{})
	recommendations := make([]string, 0)
	for _, issue := range issues {
		for _, fix := range issue.Fixes {
			key := strings.ToLower(strings.TrimSpace(fix))
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			recommendations = append(recommendations, fix)
			if len(recommendations) == 5 {
				return recommendations
			}
		}
	}
	return recommendations
}

func genericRecommendations(stats Stats, signals []Signal) []string {
	recommendations := make([]string, 0, 4)
	if stats.ErrorLines > 0 {
		recommendations = append(recommendations, "Start with the first repeated error line and verify which command or service emitted it.")
	}
	if stats.WarningLines > 0 {
		recommendations = append(recommendations, "Review warnings before the first hard failure because they often explain the later error.")
	}
	if len(signals) > 0 {
		recommendations = append(recommendations, "Group repeated failures by message pattern so you fix the root cause instead of each line separately.")
	}
	recommendations = append(recommendations, "Re-run the failing workflow with the smallest reproducible input and compare the new logs against this report.")
	if len(recommendations) > 5 {
		return recommendations[:5]
	}
	return recommendations
}
