package search

import (
	"context"
	"testing"
	"time"

	aliasapp "neoassist/internal/app/alias"
	helpapp "neoassist/internal/app/help"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
)

type aliasStub struct {
	items []aliasapp.Record
}

func (s aliasStub) Search(ctx context.Context, query string) ([]aliasapp.Record, error) {
	return s.items, nil
}

type snippetStub struct {
	items []snippetapp.Record
}

func (s snippetStub) Search(ctx context.Context, query string) ([]snippetapp.Record, error) {
	return s.items, nil
}

type historyStub struct {
	items []historyapp.Entry
}

func (s historyStub) Search(ctx context.Context, query string, limit int) ([]historyapp.Entry, error) {
	return s.items, nil
}

type helpStub struct {
	items []helpapp.SearchResult
}

func (s helpStub) Search(query string, limit int) []helpapp.SearchResult {
	return s.items
}

func TestFindRanksAliasAheadOfOtherResults(t *testing.T) {
	service := NewService(
		aliasStub{items: []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d", Description: "Start stack"}}},
		snippetStub{items: []snippetapp.Record{{Name: "deploy-stack", Body: "docker compose up -d --build"}}},
		historyStub{items: []historyapp.Entry{{Command: "docker compose ps", CreatedAt: time.Now()}}},
		helpStub{items: []helpapp.SearchResult{{Kind: "help", Name: "Docker daemon", Summary: "Docker engine guidance", Score: 2}}},
	)

	results, err := service.Find(context.Background(), "deploy", KindAll, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 {
		t.Fatalf("expected multiple results, got %d", len(results))
	}
	if results[0].Kind != KindAlias {
		t.Fatalf("expected alias to rank first, got %q", results[0].Kind)
	}
}

func TestFindFiltersByKind(t *testing.T) {
	service := NewService(
		aliasStub{items: []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d"}}},
		snippetStub{items: []snippetapp.Record{{Name: "deploy-stack", Body: "docker compose up -d --build"}}},
		historyStub{items: []historyapp.Entry{{Command: "docker compose ps", CreatedAt: time.Now()}}},
		helpStub{items: []helpapp.SearchResult{{Kind: "help", Name: "Docker daemon", Summary: "Docker engine guidance", Score: 2}}},
	)

	results, err := service.Find(context.Background(), "docker", KindHistory, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one history result, got %d", len(results))
	}
	if results[0].Kind != KindHistory {
		t.Fatalf("expected history result, got %q", results[0].Kind)
	}
}
