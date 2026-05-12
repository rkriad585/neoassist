package suggest

import (
	"context"
	"testing"
	"time"

	aliasapp "neoassist/internal/app/alias"
	historyapp "neoassist/internal/app/history"
	snippetapp "neoassist/internal/app/snippet"
)

type aliasSourceStub struct {
	items []aliasapp.Record
}

func (s aliasSourceStub) List(ctx context.Context) ([]aliasapp.Record, error) {
	return s.items, nil
}

type snippetSourceStub struct {
	items []snippetapp.Record
}

func (s snippetSourceStub) List(ctx context.Context) ([]snippetapp.Record, error) {
	return s.items, nil
}

type historySourceStub struct {
	search []historyapp.Entry
	list   []historyapp.Entry
}

func (s historySourceStub) List(ctx context.Context, limit int) ([]historyapp.Entry, error) {
	return s.list, nil
}

func (s historySourceStub) Search(ctx context.Context, query string, limit int) ([]historyapp.Entry, error) {
	return s.search, nil
}

func TestSuggestRanksAliasHighly(t *testing.T) {
	service := NewService(
		aliasSourceStub{items: []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d", Description: "Start stack"}}},
		snippetSourceStub{items: []snippetapp.Record{{Name: "venv", Body: "python -m venv .venv"}}},
		historySourceStub{search: []historyapp.Entry{{Command: "docker compose ps", ExitCode: 0, CreatedAt: time.Now()}}},
	)

	items, err := service.Suggest(context.Background(), "deploy docker", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("expected suggestions")
	}
	if items[0].Type != "alias" {
		t.Fatalf("expected alias to rank first, got %q", items[0].Type)
	}
}
