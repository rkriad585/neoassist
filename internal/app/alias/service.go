package alias

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"neoassist/internal/platform"
)

type Record struct {
	ID          int64
	Name        string
	Command     string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Repository interface {
	Save(ctx context.Context, record Record) error
	Get(ctx context.Context, name string) (Record, error)
	List(ctx context.Context) ([]Record, error)
	Search(ctx context.Context, query string) ([]Record, error)
	Delete(ctx context.Context, name string) error
}

type Runner interface {
	Run(ctx context.Context, command string) (int, error)
	ShellName() string
}

type HistoryRecorder interface {
	Record(ctx context.Context, command, shell string, exitCode int, note string) error
}

type Service struct {
	repo    Repository
	runner  Runner
	history HistoryRecorder
}

func NewService(repo Repository, runner Runner, history HistoryRecorder) *Service {
	return &Service{
		repo:    repo,
		runner:  runner,
		history: history,
	}
}

func (s *Service) Add(ctx context.Context, name, command, description string) error {
	name = strings.TrimSpace(name)
	command = strings.TrimSpace(command)
	if name == "" {
		return errors.New("alias name is required")
	}
	if command == "" {
		return errors.New("alias command is required")
	}

	now := time.Now().UTC()
	return s.SaveRecord(ctx, Record{
		Name:        name,
		Command:     command,
		Description: strings.TrimSpace(description),
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func (s *Service) SaveRecord(ctx context.Context, record Record) error {
	record.Name = strings.TrimSpace(record.Name)
	record.Command = strings.TrimSpace(record.Command)
	record.Description = strings.TrimSpace(record.Description)
	if record.Name == "" {
		return errors.New("alias name is required")
	}
	if record.Command == "" {
		return errors.New("alias command is required")
	}
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now().UTC()
	}
	if record.UpdatedAt.IsZero() {
		record.UpdatedAt = record.CreatedAt
	}
	return s.repo.Save(ctx, record)
}

func (s *Service) Get(ctx context.Context, name string) (Record, error) {
	return s.repo.Get(ctx, strings.TrimSpace(name))
}

func (s *Service) List(ctx context.Context) ([]Record, error) {
	return s.repo.List(ctx)
}

func (s *Service) Search(ctx context.Context, query string) ([]Record, error) {
	return s.repo.Search(ctx, strings.TrimSpace(query))
}

func (s *Service) Delete(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("alias name is required")
	}
	return s.repo.Delete(ctx, name)
}

func (s *Service) Resolve(ctx context.Context, name string, args []string) (Record, string, error) {
	record, err := s.Get(ctx, name)
	if err != nil {
		return Record{}, "", err
	}
	if s.runner == nil {
		return Record{}, "", errors.New("alias execution is not configured")
	}

	resolved, err := platform.ResolveCommandTemplate(record.Command, s.runner.ShellName(), args)
	if err != nil {
		return Record{}, "", fmt.Errorf("resolve alias %q: %w", record.Name, err)
	}
	return record, resolved, nil
}

func (s *Service) Run(ctx context.Context, name string, args []string) (Record, string, int, error) {
	record, resolved, err := s.Resolve(ctx, name, args)
	if err != nil {
		return Record{}, "", -1, err
	}

	exitCode, runErr := s.runner.Run(ctx, resolved)
	if s.history != nil {
		_ = s.history.Record(ctx, resolved, s.runner.ShellName(), exitCode, "alias:"+record.Name)
	}
	return record, resolved, exitCode, runErr
}
