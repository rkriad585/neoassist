package history

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Entry struct {
	ID        int64
	Command   string
	Shell     string
	ExitCode  int
	Note      string
	CreatedAt time.Time
}

type Repository interface {
	Add(ctx context.Context, entry Entry) error
	ExistsImported(ctx context.Context, command, shell, note string) (bool, error)
	List(ctx context.Context, limit int) ([]Entry, error)
	Search(ctx context.Context, query string, limit int) ([]Entry, error)
}

type Service struct {
	repo Repository
}

type ImportSummary struct {
	Imported int
	Skipped  int
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Record(ctx context.Context, command, shell string, exitCode int, note string) error {
	return s.RecordEntry(ctx, Entry{
		Command:   command,
		Shell:     shell,
		ExitCode:  exitCode,
		Note:      note,
		CreatedAt: time.Now().UTC(),
	})
}

func (s *Service) RecordEntry(ctx context.Context, entry Entry) error {
	command := strings.TrimSpace(entry.Command)
	shell := strings.TrimSpace(entry.Shell)
	note := strings.TrimSpace(entry.Note)
	if command == "" {
		return errors.New("command history entry cannot be empty")
	}
	if shell == "" {
		shell = "unknown"
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	entry.Command = command
	entry.Shell = shell
	entry.Note = note
	return s.repo.Add(ctx, entry)
}

func (s *Service) RecordImported(ctx context.Context, command, shell, note string) error {
	command = strings.TrimSpace(command)
	shell = strings.TrimSpace(shell)
	note = strings.TrimSpace(note)
	if command == "" {
		return errors.New("command history entry cannot be empty")
	}
	if shell == "" {
		shell = "unknown"
	}

	exists, err := s.repo.ExistsImported(ctx, command, shell, note)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	return s.repo.Add(ctx, Entry{
		Command:   command,
		Shell:     shell,
		ExitCode:  0,
		Note:      note,
		CreatedAt: time.Now().UTC(),
	})
}

func (s *Service) List(ctx context.Context, limit int) ([]Entry, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.List(ctx, limit)
}

func (s *Service) ListAll(ctx context.Context) ([]Entry, error) {
	return s.repo.List(ctx, 0)
}

func (s *Service) Search(ctx context.Context, query string, limit int) ([]Entry, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.Search(ctx, strings.TrimSpace(query), limit)
}

func (s *Service) Import(ctx context.Context, shell string, commands []string, note string) (ImportSummary, error) {
	summary := ImportSummary{}
	seen := make(map[string]struct{})
	for _, command := range commands {
		command = strings.TrimSpace(command)
		if command == "" {
			summary.Skipped++
			continue
		}
		key := shell + "\x00" + command
		if _, exists := seen[key]; exists {
			summary.Skipped++
			continue
		}
		seen[key] = struct{}{}
		exists, err := s.repo.ExistsImported(ctx, command, shell, strings.TrimSpace(note))
		if err != nil {
			return summary, err
		}
		if exists {
			summary.Skipped++
			continue
		}
		if err := s.RecordImported(ctx, command, shell, note); err != nil {
			return summary, err
		}
		summary.Imported++
	}
	return summary, nil
}
