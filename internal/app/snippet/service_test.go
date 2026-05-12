package snippet

import (
	"context"
	"testing"
	"time"
)

type snippetRepoStub struct {
	items map[string]Record
}

func (s *snippetRepoStub) Save(ctx context.Context, record Record) error {
	if s.items == nil {
		s.items = make(map[string]Record)
	}
	s.items[record.Name] = record
	return nil
}

func (s *snippetRepoStub) Get(ctx context.Context, name string) (Record, error) {
	return s.items[name], nil
}

func (s *snippetRepoStub) List(ctx context.Context) ([]Record, error) {
	out := make([]Record, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	return out, nil
}

func (s *snippetRepoStub) Search(ctx context.Context, query string) ([]Record, error) {
	return s.List(ctx)
}

func (s *snippetRepoStub) Delete(ctx context.Context, name string) error {
	delete(s.items, name)
	return nil
}

type snippetRunnerStub struct {
	command  string
	exitCode int
}

func (s *snippetRunnerStub) Run(ctx context.Context, command string) (int, error) {
	s.command = command
	return s.exitCode, nil
}

func (s *snippetRunnerStub) ShellName() string {
	return "bash"
}

type snippetHistoryStub struct {
	command  string
	shell    string
	exitCode int
	note     string
}

func (s *snippetHistoryStub) Record(ctx context.Context, command, shell string, exitCode int, note string) error {
	s.command = command
	s.shell = shell
	s.exitCode = exitCode
	s.note = note
	return nil
}

func TestRunExecutesSnippetAndRecordsHistory(t *testing.T) {
	repo := &snippetRepoStub{
		items: map[string]Record{
			"deploy": {
				Name:      "deploy",
				Body:      "docker compose up -d {1}",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
	runner := &snippetRunnerStub{exitCode: 0}
	history := &snippetHistoryStub{}
	service := NewService(repo, runner, history)

	record, resolved, exitCode, err := service.Run(context.Background(), "deploy", []string{"web"})
	if err != nil {
		t.Fatal(err)
	}
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if record.Name != "deploy" {
		t.Fatalf("expected deploy snippet, got %q", record.Name)
	}
	if resolved != "docker compose up -d 'web'" {
		t.Fatalf("expected resolved command to include argument, got %q", resolved)
	}
	if runner.command != "docker compose up -d 'web'" {
		t.Fatalf("expected runner command to match snippet body, got %q", runner.command)
	}
	if history.note != "snippet:deploy" {
		t.Fatalf("expected snippet history note, got %q", history.note)
	}
}
