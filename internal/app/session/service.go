package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	StatusActive    = "active"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

type Record struct {
	ID        int64
	Title     string
	Objective string
	Status    string
	Shell     string
	CWD       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Event struct {
	ID        int64
	SessionID int64
	Type      string
	Summary   string
	Payload   string
	CreatedAt time.Time
}

type Export struct {
	Session Record  `json:"session"`
	Events  []Event `json:"events"`
}

type Repository interface {
	Create(ctx context.Context, record Record) (Record, error)
	Get(ctx context.Context, id int64) (Record, error)
	List(ctx context.Context, limit int) ([]Record, error)
	Search(ctx context.Context, query string, limit int) ([]Record, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	AddEvent(ctx context.Context, event Event) (Event, error)
	ListEvents(ctx context.Context, sessionID int64, limit int) ([]Event, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, title, objective, shell, cwd string) (Record, error) {
	if s.repo == nil {
		return Record{}, errors.New("session storage is not configured")
	}
	objective = strings.TrimSpace(objective)
	if objective == "" {
		return Record{}, errors.New("session objective is required")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = objective
	}
	now := time.Now().UTC()
	return s.repo.Create(ctx, Record{
		Title:     compact(title, 80),
		Objective: objective,
		Status:    StatusActive,
		Shell:     strings.TrimSpace(shell),
		CWD:       strings.TrimSpace(cwd),
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func (s *Service) Get(ctx context.Context, id int64) (Record, error) {
	if s.repo == nil {
		return Record{}, errors.New("session storage is not configured")
	}
	if id <= 0 {
		return Record{}, errors.New("session id must be positive")
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, limit int) ([]Record, error) {
	if s.repo == nil {
		return nil, errors.New("session storage is not configured")
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.List(ctx, limit)
}

func (s *Service) Search(ctx context.Context, query string, limit int) ([]Record, error) {
	if s.repo == nil {
		return nil, errors.New("session storage is not configured")
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return s.List(ctx, limit)
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.Search(ctx, query, limit)
}

func (s *Service) Fork(ctx context.Context, sourceID int64, title string) (Record, error) {
	source, err := s.Get(ctx, sourceID)
	if err != nil {
		return Record{}, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Fork of " + source.Title
	}
	record, err := s.Create(ctx, title, source.Objective, source.Shell, source.CWD)
	if err != nil {
		return Record{}, err
	}
	if _, err := s.AddEvent(ctx, record.ID, "session_forked", fmt.Sprintf("Forked from session %d.", source.ID), map[string]any{
		"source_session_id": source.ID,
		"source_title":      source.Title,
	}); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (s *Service) Resume(ctx context.Context, id int64) (Record, []Event, error) {
	record, err := s.Get(ctx, id)
	if err != nil {
		return Record{}, nil, err
	}
	if err := s.repo.UpdateStatus(ctx, id, StatusActive); err != nil {
		return Record{}, nil, err
	}
	record.Status = StatusActive
	record.UpdatedAt = time.Now().UTC()
	if _, err := s.AddEvent(ctx, id, "session_resumed", "Session was resumed from the CLI.", map[string]any{"session_id": id}); err != nil {
		return Record{}, nil, err
	}
	events, err := s.Events(ctx, id, 20)
	return record, events, err
}

func (s *Service) Complete(ctx context.Context, id int64, failed bool) error {
	if s.repo == nil || id <= 0 {
		return nil
	}
	status := StatusCompleted
	if failed {
		status = StatusFailed
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *Service) AddEvent(ctx context.Context, sessionID int64, eventType, summary string, payload any) (Event, error) {
	if s.repo == nil {
		return Event{}, errors.New("session storage is not configured")
	}
	if sessionID <= 0 {
		return Event{}, errors.New("session id must be positive")
	}
	eventType = strings.TrimSpace(eventType)
	if eventType == "" {
		return Event{}, errors.New("session event type is required")
	}
	encoded, err := encodePayload(payload)
	if err != nil {
		return Event{}, err
	}
	return s.repo.AddEvent(ctx, Event{
		SessionID: sessionID,
		Type:      eventType,
		Summary:   strings.TrimSpace(summary),
		Payload:   encoded,
		CreatedAt: time.Now().UTC(),
	})
}

func (s *Service) Events(ctx context.Context, sessionID int64, limit int) ([]Event, error) {
	if s.repo == nil {
		return nil, errors.New("session storage is not configured")
	}
	if sessionID <= 0 {
		return nil, errors.New("session id must be positive")
	}
	return s.repo.ListEvents(ctx, sessionID, limit)
}

func (s *Service) Export(ctx context.Context, id int64) (Export, error) {
	record, err := s.Get(ctx, id)
	if err != nil {
		return Export{}, err
	}
	events, err := s.Events(ctx, id, 0)
	if err != nil {
		return Export{}, err
	}
	return Export{Session: record, Events: events}, nil
}

func encodePayload(payload any) (string, error) {
	if payload == nil {
		return "{}", nil
	}
	if raw, ok := payload.(string); ok {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "{}", nil
		}
		if json.Valid([]byte(raw)) {
			return raw, nil
		}
		payload = map[string]string{"value": raw}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode session event payload: %w", err)
	}
	return string(encoded), nil
}

func compact(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return strings.TrimSpace(value[:limit-3]) + "..."
}
