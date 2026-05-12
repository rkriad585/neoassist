package help

import (
	"context"
	"strings"
	"testing"

	aliasapp "neoassist/internal/app/alias"
	snippetapp "neoassist/internal/app/snippet"
	"neoassist/internal/platform"
)

type inspectorStub struct {
	items      map[string]platform.CommandInspection
	candidates []string
}

func (s inspectorStub) Inspect(ctx context.Context, name string) (platform.CommandInspection, error) {
	item, ok := s.items[name]
	if !ok {
		return platform.CommandInspection{}, platform.ErrCommandNotFound
	}
	return item, nil
}

func (s inspectorStub) Candidates(ctx context.Context) ([]string, error) {
	return append([]string(nil), s.candidates...), nil
}

type aliasStub struct {
	item  aliasapp.Record
	items []aliasapp.Record
}

func (s aliasStub) Get(ctx context.Context, name string) (aliasapp.Record, error) {
	if s.item.Name == name {
		return s.item, nil
	}
	return aliasapp.Record{}, context.Canceled
}

func (s aliasStub) List(ctx context.Context) ([]aliasapp.Record, error) {
	return append([]aliasapp.Record(nil), s.items...), nil
}

type snippetStub struct {
	item  snippetapp.Record
	items []snippetapp.Record
}

func (s snippetStub) Get(ctx context.Context, name string) (snippetapp.Record, error) {
	if s.item.Name == name {
		return s.item, nil
	}
	return snippetapp.Record{}, context.Canceled
}

func (s snippetStub) List(ctx context.Context) ([]snippetapp.Record, error) {
	return append([]snippetapp.Record(nil), s.items...), nil
}

func TestLookupMatchesKnownTopic(t *testing.T) {
	service := NewService("powershell", nil, nil, inspectorStub{})

	response := service.Lookup("git merge conflict")

	if response.Title != "Git merge conflict" {
		t.Fatalf("expected merge conflict response, got %q", response.Title)
	}
	if len(response.SuggestedCommands) == 0 {
		t.Fatal("expected suggested commands for known topic")
	}
}

func TestLookupBuildsCommandGuideFromRuntimeInspection(t *testing.T) {
	service := NewService("powershell", nil, nil, inspectorStub{
		items: map[string]platform.CommandInspection{
			"pwd": {
				Query:      "pwd",
				Name:       "pwd",
				Kind:       "alias",
				Shell:      "powershell",
				Definition: "Get-Location",
				Available:  true,
			},
		},
	})

	response := service.Lookup("pwd")

	if response.Title != "pwd command guide" {
		t.Fatalf("expected pwd command guide, got %q", response.Title)
	}
	if len(response.Details) == 0 || response.Details[1][1] != "alias" {
		t.Fatalf("expected alias details, got %#v", response.Details)
	}
	if len(response.SuggestedCommands) == 0 {
		t.Fatal("expected suggested commands for inspected command")
	}
}

func TestLookupFallsBackToKnownShellAliasWhenInspectorMisses(t *testing.T) {
	service := NewService("powershell", nil, nil, inspectorStub{})

	response := service.Lookup("pwd")

	if response.Title != "pwd command guide" {
		t.Fatalf("expected pwd command guide, got %q", response.Title)
	}
	if len(response.Details) < 2 || response.Details[1][1] != "alias" {
		t.Fatalf("expected alias fallback details, got %#v", response.Details)
	}
	if strings.Contains(strings.ToLower(response.Summary), "did not resolve") {
		t.Fatalf("expected shell alias fallback to mark pwd as available, got summary %q", response.Summary)
	}
}

func TestLookupRecognizesSavedAlias(t *testing.T) {
	service := NewService("powershell", aliasStub{
		item:  aliasapp.Record{Name: "deploy", Command: "docker compose up -d", Description: "Start local stack"},
		items: []aliasapp.Record{{Name: "deploy", Command: "docker compose up -d", Description: "Start local stack"}},
	}, nil, inspectorStub{})

	response := service.Lookup("deploy")

	if response.Title != "Alias deploy" {
		t.Fatalf("expected alias help response, got %q", response.Title)
	}
	if response.Details[0][1] != "neoassist alias" {
		t.Fatalf("expected alias type details, got %#v", response.Details)
	}
}

func TestLookupSuggestsClosestMatchForUnknownCommand(t *testing.T) {
	service := NewService("powershell", nil, nil, inspectorStub{
		candidates: []string{"ffmpeg", "git", "pwd"},
	})

	response := service.Lookup("ffmpag")

	if response.Title != `Command "ffmpag" was not found` {
		t.Fatalf("expected not found response, got %q", response.Title)
	}
	if len(response.RelatedTopics) == 0 || response.RelatedTopics[0] != "ffmpeg" {
		t.Fatalf("expected ffmpeg to be suggested, got %#v", response.RelatedTopics)
	}
}
