package suggest

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	aliasapp "neoassist/internal/app/alias"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
)

type AliasSource interface {
	List(ctx context.Context) ([]aliasapp.Record, error)
}

type SnippetSource interface {
	List(ctx context.Context) ([]snippetapp.Record, error)
}

type HistorySource interface {
	List(ctx context.Context, limit int) ([]historyapp.Entry, error)
	Search(ctx context.Context, query string, limit int) ([]historyapp.Entry, error)
}

type Suggestion struct {
	Type    string
	Name    string
	Command string
	Detail  string
	Reason  string
	Score   float64
}

type Service struct {
	aliases  AliasSource
	snippets SnippetSource
	history  HistorySource
}

func NewService(aliases AliasSource, snippets SnippetSource, history HistorySource) *Service {
	return &Service{
		aliases:  aliases,
		snippets: snippets,
		history:  history,
	}
}

func (s *Service) Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	query = strings.TrimSpace(query)
	if limit <= 0 {
		limit = 8
	}

	suggestions := make([]Suggestion, 0)
	tokens := tokenize(query)

	aliases, err := s.aliases.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range aliases {
		score := scoreText(tokens, record.Name, record.Command, record.Description) + 3
		score += nameBoost(tokens, record.Name)
		if query == "" {
			score = 3
		}
		if score <= 0 {
			continue
		}
		reason := "Alias name or command matches the query."
		if strings.EqualFold(record.Name, query) {
			reason = "Exact alias name match."
			score += 10
		}
		suggestions = append(suggestions, Suggestion{
			Type:    "alias",
			Name:    record.Name,
			Command: record.Command,
			Detail:  record.Description,
			Reason:  reason,
			Score:   score,
		})
	}

	snippets, err := s.snippets.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range snippets {
		score := scoreText(tokens, record.Name, record.Body, record.Description, record.Tags) + 1.5
		score += nameBoost(tokens, record.Name)
		if query == "" {
			score = 1.5
		}
		if score <= 0 {
			continue
		}
		suggestions = append(suggestions, Suggestion{
			Type:    "snippet",
			Name:    record.Name,
			Command: record.Body,
			Detail:  joinDetail(record.Description, record.Tags),
			Reason:  "Snippet content overlaps with the query.",
			Score:   score,
		})
	}

	historyEntries, err := s.history.Search(ctx, query, 40)
	if err != nil {
		return nil, err
	}
	if len(historyEntries) == 0 {
		historyEntries, err = s.history.List(ctx, 40)
		if err != nil {
			return nil, err
		}
	}

	seenHistory := make(map[string]bool)
	for _, entry := range historyEntries {
		if seenHistory[entry.Command] {
			continue
		}
		seenHistory[entry.Command] = true

		score := scoreText(tokens, entry.Command, entry.Note)
		if entry.ExitCode == 0 {
			score += 2
		}
		score += recencyBoost(entry.CreatedAt)
		if query == "" && entry.ExitCode == 0 {
			score += 2
		}
		if score <= 0 {
			continue
		}

		reason := "Recent history entry related to the query."
		if entry.ExitCode == 0 {
			reason = "Recent successful command related to the query."
		}

		suggestions = append(suggestions, Suggestion{
			Type:    "history",
			Name:    "recent",
			Command: entry.Command,
			Detail:  entry.Note,
			Reason:  reason,
			Score:   score,
		})
	}

	sort.SliceStable(suggestions, func(i, j int) bool {
		if suggestions[i].Score == suggestions[j].Score {
			return suggestions[i].Command < suggestions[j].Command
		}
		return suggestions[i].Score > suggestions[j].Score
	})

	if len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}
	return suggestions, nil
}

func tokenize(query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	replacer := strings.NewReplacer("-", " ", "_", " ", "\"", "", "'", "")
	return strings.Fields(replacer.Replace(query))
}

func scoreText(tokens []string, fields ...string) float64 {
	if len(tokens) == 0 {
		return 0
	}

	combined := strings.ToLower(strings.Join(fields, " "))
	score := 0.0
	for _, token := range tokens {
		switch {
		case token == "":
			continue
		case strings.Contains(combined, token):
			score += 2
		case strings.Contains(token, combined):
			score += 0.5
		}
	}
	return score
}

func recencyBoost(value time.Time) float64 {
	if value.IsZero() {
		return 0
	}
	hours := time.Since(value).Hours()
	if hours < 1 {
		return 3
	}
	return math.Max(0.2, 3-(hours/48))
}

func joinDetail(description, tags string) string {
	description = strings.TrimSpace(description)
	tags = strings.TrimSpace(tags)
	switch {
	case description != "" && tags != "":
		return description + " | " + tags
	case description != "":
		return description
	default:
		return tags
	}
}

func nameBoost(tokens []string, name string) float64 {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return 0
	}

	boost := 0.0
	for _, token := range tokens {
		switch {
		case token == "":
			continue
		case token == name:
			boost += 6
		case strings.Contains(name, token):
			boost += 3
		}
	}
	return boost
}
