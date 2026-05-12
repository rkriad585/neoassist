package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	sessionapp "neoassist/internal/app/session"
)

func TestSessionRepositoryCreateEventsAndResumeState(t *testing.T) {
	tempDir := t.TempDir()
	store, err := Open(filepath.Join(tempDir, "neoassist.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = store.Close() }()

	repo := NewSessionRepository(store.DB())
	createdAt := time.Now().UTC()
	record, err := repo.Create(context.Background(), sessionapp.Record{
		Title:     "Fix failing tests",
		Objective: "Fix failing tests",
		Status:    sessionapp.StatusActive,
		Shell:     "powershell",
		CWD:       tempDir,
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if record.ID == 0 {
		t.Fatalf("expected session id")
	}

	event, err := repo.AddEvent(context.Background(), sessionapp.Event{
		SessionID: record.ID,
		Type:      "agent_plan",
		Summary:   "Planned test repair.",
		Payload:   `{"steps":1}`,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("add event: %v", err)
	}
	if event.ID == 0 {
		t.Fatalf("expected event id")
	}

	events, err := repo.ListEvents(context.Background(), record.ID, 10)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) != 1 || events[0].Type != "agent_plan" {
		t.Fatalf("unexpected events %#v", events)
	}

	if err := repo.UpdateStatus(context.Background(), record.ID, sessionapp.StatusCompleted); err != nil {
		t.Fatalf("update status: %v", err)
	}
	stored, err := repo.Get(context.Background(), record.ID)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if stored.Status != sessionapp.StatusCompleted {
		t.Fatalf("expected completed status, got %q", stored.Status)
	}

	matches, err := repo.Search(context.Background(), "repair", 10)
	if err != nil {
		t.Fatalf("search sessions: %v", err)
	}
	if len(matches) != 1 || matches[0].ID != record.ID {
		t.Fatalf("expected search to find session %d, got %#v", record.ID, matches)
	}
}
