package alias

import (
	"context"
	"testing"
	"time"
)

type aliasRepoStub struct {
	items map[string]Record
}

func (s *aliasRepoStub) Save(ctx context.Context, record Record) error {
	if s.items == nil {
		s.items = make(map[string]Record)
	}
	s.items[record.Name] = record
	return nil
}

func (s *aliasRepoStub) Get(ctx context.Context, name string) (Record, error) {
	return s.items[name], nil
}

func (s *aliasRepoStub) List(ctx context.Context) ([]Record, error) {
	out := make([]Record, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	return out, nil
}

func (s *aliasRepoStub) Search(ctx context.Context, query string) ([]Record, error) {
	return s.List(ctx)
}

func (s *aliasRepoStub) Delete(ctx context.Context, name string) error {
	delete(s.items, name)
	return nil
}

type aliasRunnerStub struct {
	command  string
	exitCode int
}

func (s *aliasRunnerStub) Run(ctx context.Context, command string) (int, error) {
	s.command = command
	return s.exitCode, nil
}

func (s *aliasRunnerStub) ShellName() string {
	return "powershell"
}

type aliasHistoryStub struct {
	command  string
	shell    string
	exitCode int
	note     string
}

func (s *aliasHistoryStub) Record(ctx context.Context, command, shell string, exitCode int, note string) error {
	s.command = command
	s.shell = shell
	s.exitCode = exitCode
	s.note = note
	return nil
}

func TestResolveAppendsQuotedArgsWhenTemplateHasNoPlaceholders(t *testing.T) {
	service := NewService(
		&aliasRepoStub{items: map[string]Record{
			"deploy": {Name: "deploy", Command: "docker compose up -d", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}},
		&aliasRunnerStub{},
		&aliasHistoryStub{},
	)

	record, resolved, err := service.Resolve(context.Background(), "deploy", []string{"web api"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Name != "deploy" {
		t.Fatalf("expected deploy alias, got %q", record.Name)
	}
	if resolved != "docker compose up -d 'web api'" {
		t.Fatalf("unexpected resolved command %q", resolved)
	}
}

func TestRunResolvesPositionalTemplateAndRecordsHistory(t *testing.T) {
	runner := &aliasRunnerStub{exitCode: 0}
	history := &aliasHistoryStub{}
	service := NewService(
		&aliasRepoStub{items: map[string]Record{
			"logpod": {Name: "logpod", Command: "kubectl logs {1} -n {2}", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}},
		runner,
		history,
	)

	_, resolved, exitCode, err := service.Run(context.Background(), "logpod", []string{"api-6dd9f", "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	expected := "kubectl logs 'api-6dd9f' -n 'staging'"
	if resolved != expected {
		t.Fatalf("expected resolved command %q, got %q", expected, resolved)
	}
	if runner.command != expected {
		t.Fatalf("expected runner command %q, got %q", expected, runner.command)
	}
	if history.note != "alias:logpod" {
		t.Fatalf("expected alias history note, got %q", history.note)
	}
}
