package snippet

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
	Body        string
	Description string
	Tags        string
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
	return &Service{repo: repo, runner: runner, history: history}
}

func (s *Service) Add(ctx context.Context, name, body, description, tags string) error {
	name = strings.TrimSpace(name)
	body = strings.TrimSpace(body)
	if name == "" {
		return errors.New("snippet name is required")
	}
	if body == "" {
		return errors.New("snippet body is required")
	}

	now := time.Now().UTC()
	return s.SaveRecord(ctx, Record{
		Name:        name,
		Body:        body,
		Description: strings.TrimSpace(description),
		Tags:        strings.TrimSpace(tags),
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func (s *Service) SaveRecord(ctx context.Context, record Record) error {
	record.Name = strings.TrimSpace(record.Name)
	record.Body = strings.TrimSpace(record.Body)
	record.Description = strings.TrimSpace(record.Description)
	record.Tags = strings.TrimSpace(record.Tags)
	if record.Name == "" {
		return errors.New("snippet name is required")
	}
	if record.Body == "" {
		return errors.New("snippet body is required")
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
		return errors.New("snippet name is required")
	}
	return s.repo.Delete(ctx, name)
}

func (s *Service) Resolve(ctx context.Context, name string, args []string) (Record, string, error) {
	record, err := s.Get(ctx, name)
	if err != nil {
		return Record{}, "", err
	}
	if s.runner == nil {
		return Record{}, "", errors.New("snippet execution is not configured")
	}

	resolved, err := platform.ResolveCommandTemplate(record.Body, s.runner.ShellName(), args)
	if err != nil {
		return Record{}, "", fmt.Errorf("resolve snippet %q: %w", record.Name, err)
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
		_ = s.history.Record(ctx, resolved, s.runner.ShellName(), exitCode, "snippet:"+record.Name)
	}
	return record, resolved, exitCode, runErr
}
