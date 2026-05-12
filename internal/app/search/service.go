package search

import (
	"context"
	"sort"
	"strings"
	"time"

	aliasapp "neoassist/internal/app/alias"
	helpapp "neoassist/internal/app/help"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
)

type Kind string

const (
	KindAll     Kind = "all"
	KindAlias   Kind = "alias"
	KindSnippet Kind = "snippet"
	KindHistory Kind = "history"
	KindHelp    Kind = "help"
)

type Result struct {
	Kind      Kind
	Name      string
	Summary   string
	Preview   string
	CreatedAt time.Time
	Score     int
}

type aliasSource interface {
	Search(ctx context.Context, query string) ([]aliasapp.Record, error)
}

type snippetSource interface {
	Search(ctx context.Context, query string) ([]snippetapp.Record, error)
}

type historySource interface {
	Search(ctx context.Context, query string, limit int) ([]historyapp.Entry, error)
}

type helpSource interface {
	Search(query string, limit int) []helpapp.SearchResult
}

type Service struct {
	aliases  aliasSource
	snippets snippetSource
	history  historySource
	help     helpSource
}

func NewService(aliases aliasSource, snippets snippetSource, history historySource, help helpSource) *Service {
	return &Service{
		aliases:  aliases,
		snippets: snippets,
		history:  history,
		help:     help,
	}
}

func (s *Service) Find(ctx context.Context, query string, kind Kind, limit int) ([]Result, error) {
	normalized := strings.ToLower(strings.TrimSpace(query))
	if limit <= 0 {
		limit = 12
	}

	results := make([]Result, 0)
	if kind == KindAll || kind == KindAlias {
		aliases, err := s.aliases.Search(ctx, query)
		if err != nil {
			return nil, err
		}
		for _, item := range aliases {
			score := rankMatch(normalized, item.Name, item.Command, item.Description)
			if normalized != "" && score == 0 {
				continue
			}
			results = append(results, Result{
				Kind:    KindAlias,
				Name:    item.Name,
				Summary: item.Description,
				Preview: item.Command,
				Score:   scoreOrDefault(score),
			})
		}
	}

	if kind == KindAll || kind == KindSnippet {
		snippets, err := s.snippets.Search(ctx, query)
		if err != nil {
			return nil, err
		}
		for _, item := range snippets {
			score := rankMatch(normalized, item.Name, item.Description, item.Tags, item.Body)
			results = append(results, Result{
				Kind:    KindSnippet,
				Name:    item.Name,
				Summary: item.Description,
				Preview: compact(item.Body, 88),
				Score:   scoreOrDefault(score),
			})
		}
	}

	if kind == KindAll || kind == KindHistory {
		history, err := s.history.Search(ctx, query, limit)
		if err != nil {
			return nil, err
		}
		for _, item := range history {
			score := rankMatch(normalized, item.Command, item.Note, item.Shell)
			results = append(results, Result{
				Kind:      KindHistory,
				Name:      compact(item.Command, 72),
				Summary:   item.Note,
				Preview:   item.Shell,
				CreatedAt: item.CreatedAt,
				Score:     scoreOrDefault(score),
			})
		}
	}

	if kind == KindAll || kind == KindHelp {
		for _, item := range s.help.Search(query, limit) {
			helpKind := KindHelp
			if item.Kind == "command" {
				helpKind = KindHelp
			}
			results = append(results, Result{
				Kind:    helpKind,
				Name:    item.Name,
				Summary: item.Summary,
				Preview: item.Kind,
				Score:   scoreOrDefault(item.Score),
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			if results[i].Kind == results[j].Kind {
				return results[i].Name < results[j].Name
			}
			return kindPriority(results[i].Kind) < kindPriority(results[j].Kind)
		}
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		return results[:limit], nil
	}
	return results, nil
}

func rankMatch(query string, values ...string) int {
	if query == "" {
		return 1
	}

	score := 0
	for index, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized == "" {
			continue
		}
		switch {
		case normalized == query:
			score = max(score, 12-index)
		case strings.Contains(normalized, query):
			score = max(score, 8-index)
		case containsAllTokens(normalized, query):
			score = max(score, 5-index)
		}
	}
	return score
}

func containsAllTokens(value, query string) bool {
	for _, token := range strings.Fields(query) {
		if !strings.Contains(value, token) {
			return false
		}
	}
	return true
}

func compact(value string, limit int) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return strings.TrimSpace(value[:limit-3]) + "..."
}

func kindPriority(kind Kind) int {
	switch kind {
	case KindAlias:
		return 0
	case KindSnippet:
		return 1
	case KindHistory:
		return 2
	default:
		return 3
	}
}

func scoreOrDefault(score int) int {
	if score <= 0 {
		return 1
	}
	return score
}

func max(left, right int) int {
	if left > right {
		return left
	}
	return right
}
