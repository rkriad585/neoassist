package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	agentapp "neoassist/internal/app/agent"
)

func TestAgentRunRepositorySaveAndList(t *testing.T) {
	tempDir := t.TempDir()
	store, err := Open(filepath.Join(tempDir, "neoassist.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = store.Close() }()

	repo := NewAgentRunRepository(store.DB())
	record, err := repo.SaveRun(context.Background(), agentapp.RunRecord{
		SessionID: 7,
		Goal:      "inspect repo",
		Command:   "git status -sb",
		Source:    "heuristic",
		Status:    "success",
		Shell:     "powershell",
		CWD:       tempDir,
		ExitCode:  0,
		Duration:  150 * time.Millisecond,
		Summary:   "Inspect repository state.",
		Stdout:    "On branch main",
		Stderr:    "",
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("save run: %v", err)
	}
	if record.ID == 0 {
		t.Fatalf("expected inserted record ID")
	}

	stored, err := repo.GetRun(context.Background(), record.ID)
	if err != nil {
		t.Fatalf("get run: %v", err)
	}
	if stored.Command != record.Command {
		t.Fatalf("expected command %q, got %q", record.Command, stored.Command)
	}
	if stored.SessionID != 7 {
		t.Fatalf("expected session id 7, got %d", stored.SessionID)
	}
	if stored.Duration != 150*time.Millisecond {
		t.Fatalf("expected duration 150ms, got %s", stored.Duration)
	}

	items, err := repo.ListRuns(context.Background(), 10)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 run, got %d", len(items))
	}
}
