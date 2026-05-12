package agent

import (
	"context"
	"testing"
	"time"

	aliasapp "neoassist/internal/app/alias"
	explainapp "neoassist/internal/app/explain"
	sessionapp "neoassist/internal/app/session"
	snippetapp "neoassist/internal/app/snippet"
	suggestapp "neoassist/internal/app/suggest"
	"neoassist/internal/platform"
)

type aliasResolverStub struct {
	record   aliasapp.Record
	resolved string
	err      error
}

func (s *aliasResolverStub) Get(ctx context.Context, name string) (aliasapp.Record, error) {
	return s.record, s.err
}

func (s *aliasResolverStub) Resolve(ctx context.Context, name string, args []string) (aliasapp.Record, string, error) {
	return s.record, s.resolved, s.err
}

type snippetResolverStub struct {
	record   snippetapp.Record
	resolved string
	err      error
}

func (s *snippetResolverStub) Get(ctx context.Context, name string) (snippetapp.Record, error) {
	return s.record, s.err
}

func (s *snippetResolverStub) Resolve(ctx context.Context, name string, args []string) (snippetapp.Record, string, error) {
	return s.record, s.resolved, s.err
}

type suggesterStub struct {
	items []suggestapp.Suggestion
	err   error
}

func (s *suggesterStub) Suggest(ctx context.Context, query string, limit int) ([]suggestapp.Suggestion, error) {
	return s.items, s.err
}

type inspectorStub struct {
	commands map[string]bool
}

func (s *inspectorStub) Inspect(ctx context.Context, name string) (platform.CommandInspection, error) {
	if s.commands[name] {
		return platform.CommandInspection{
			Name:      name,
			Kind:      "application",
			Shell:     "powershell",
			Available: true,
		}, nil
	}
	return platform.CommandInspection{}, platform.ErrCommandNotFound
}

func (s *inspectorStub) Candidates(ctx context.Context) ([]string, error) {
	items := make([]string, 0, len(s.commands))
	for name := range s.commands {
		items = append(items, name)
	}
	return items, nil
}

type runnerStub struct {
	shell  string
	result platform.ExecutionResult
	err    error
}

func (s *runnerStub) RunCaptured(ctx context.Context, command string, opts platform.ExecutionOptions) (platform.ExecutionResult, error) {
	result := s.result
	result.Command = command
	result.Shell = s.shell
	if result.StartedAt.IsZero() {
		result.StartedAt = time.Now().UTC()
		result.CompletedAt = result.StartedAt.Add(25 * time.Millisecond)
		result.Duration = 25 * time.Millisecond
	}
	return result, s.err
}

func (s *runnerStub) ShellName() string {
	return s.shell
}

type repoStub struct {
	items []RunRecord
}

func (s *repoStub) SaveRun(ctx context.Context, record RunRecord) (RunRecord, error) {
	record.ID = int64(len(s.items) + 1)
	s.items = append(s.items, record)
	return record, nil
}

func (s *repoStub) GetRun(ctx context.Context, id int64) (RunRecord, error) {
	for _, item := range s.items {
		if item.ID == id {
			return item, nil
		}
	}
	return RunRecord{}, context.Canceled
}

func (s *repoStub) ListRuns(ctx context.Context, limit int) ([]RunRecord, error) {
	if limit <= 0 || limit > len(s.items) {
		limit = len(s.items)
	}
	items := append([]RunRecord(nil), s.items...)
	if limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

type historyStub struct {
	commands []string
}

func (s *historyStub) Record(ctx context.Context, command, shell string, exitCode int, note string) error {
	s.commands = append(s.commands, command)
	return nil
}

type sessionStub struct {
	next    int64
	records map[int64]sessionapp.Record
	events  []sessionapp.Event
}

func newSessionStub() *sessionStub {
	return &sessionStub{next: 1, records: make(map[int64]sessionapp.Record)}
}

func (s *sessionStub) Create(ctx context.Context, title, objective, shell, cwd string) (sessionapp.Record, error) {
	record := sessionapp.Record{
		ID:        s.next,
		Title:     title,
		Objective: objective,
		Status:    sessionapp.StatusActive,
		Shell:     shell,
		CWD:       cwd,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	s.records[record.ID] = record
	s.next++
	return record, nil
}

func (s *sessionStub) Get(ctx context.Context, id int64) (sessionapp.Record, error) {
	record, ok := s.records[id]
	if !ok {
		return sessionapp.Record{}, context.Canceled
	}
	return record, nil
}

func (s *sessionStub) Complete(ctx context.Context, id int64, failed bool) error {
	record := s.records[id]
	if failed {
		record.Status = sessionapp.StatusFailed
	} else {
		record.Status = sessionapp.StatusCompleted
	}
	s.records[id] = record
	return nil
}

func (s *sessionStub) AddEvent(ctx context.Context, sessionID int64, eventType, summary string, payload any) (sessionapp.Event, error) {
	event := sessionapp.Event{
		ID:        int64(len(s.events) + 1),
		SessionID: sessionID,
		Type:      eventType,
		Summary:   summary,
		CreatedAt: time.Now().UTC(),
	}
	s.events = append(s.events, event)
	return event, nil
}

func TestPlanForceCommandResolvesAlias(t *testing.T) {
	service := NewService(
		&repoStub{},
		&aliasResolverStub{
			record:   aliasapp.Record{Name: "deploy"},
			resolved: "docker compose up -d",
		},
		&snippetResolverStub{err: platform.ErrCommandNotFound},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"docker": true}},
		explainapp.NewService(),
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		nil,
		8,
	)

	plan, err := service.Plan(context.Background(), "deploy", PlanOptions{ForceCommand: true})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if plan.Mode != "command" {
		t.Fatalf("expected command mode, got %q", plan.Mode)
	}
	if len(plan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(plan.Steps))
	}
	if plan.Steps[0].Source != "alias" {
		t.Fatalf("expected alias source, got %q", plan.Steps[0].Source)
	}
	if plan.Steps[0].Command != "docker compose up -d" {
		t.Fatalf("unexpected resolved command %q", plan.Steps[0].Command)
	}
}

func TestPlanGoalUsesHeuristics(t *testing.T) {
	service := NewService(
		&repoStub{},
		&aliasResolverStub{err: platform.ErrCommandNotFound},
		&snippetResolverStub{err: platform.ErrCommandNotFound},
		&suggesterStub{items: []suggestapp.Suggestion{{
			Type:    "history",
			Name:    "recent",
			Command: "Write-Output agent-ready",
			Reason:  "Recent successful command related to the query.",
		}}},
		&inspectorStub{commands: map[string]bool{"docker": true}},
		explainapp.NewService(),
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		nil,
		8,
	)

	plan, err := service.Plan(context.Background(), "check docker daemon", PlanOptions{})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan.Steps) == 0 {
		t.Fatalf("expected at least one step")
	}
	if plan.Steps[0].Command != "docker info" {
		t.Fatalf("expected docker info step, got %q", plan.Steps[0].Command)
	}
	for _, step := range plan.Steps {
		if step.Command == "Write-Output agent-ready" {
			t.Fatalf("expected unrelated history suggestion to be filtered out")
		}
	}
}

func TestExecutePlanPersistsRun(t *testing.T) {
	repo := &repoStub{}
	history := &historyStub{}
	service := NewService(
		repo,
		&aliasResolverStub{},
		&snippetResolverStub{},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"git": true}},
		explainapp.NewService(),
		&runnerStub{
			shell: "powershell",
			result: platform.ExecutionResult{
				ExitCode:    0,
				Stdout:      "On branch main",
				StartedAt:   time.Now().UTC(),
				CompletedAt: time.Now().UTC().Add(50 * time.Millisecond),
				Duration:    50 * time.Millisecond,
			},
		},
		nil,
		history,
		nil,
		8,
	)

	result, err := service.ExecutePlan(context.Background(), Plan{
		Mode:       "goal",
		Goal:       "inspect repo",
		Shell:      "powershell",
		Summary:    "Inspect the repo state.",
		Confidence: "high",
		Steps: []Step{{
			Command:  "git status -sb",
			Reason:   "Inspect repo state.",
			Source:   "heuristic",
			Risk:     "low",
			Runnable: true,
		}},
	}, RunSelection{})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(result.Steps) != 1 {
		t.Fatalf("expected 1 executed step, got %d", len(result.Steps))
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected 1 saved run, got %d", len(repo.items))
	}
	if repo.items[0].Status != "success" {
		t.Fatalf("expected success status, got %q", repo.items[0].Status)
	}
	if len(history.commands) != 1 || history.commands[0] != "git status -sb" {
		t.Fatalf("expected history to record the executed command, got %#v", history.commands)
	}
}

func TestStartAndExecuteRecordsSessionTimeline(t *testing.T) {
	repo := &repoStub{}
	sessions := newSessionStub()
	service := NewService(
		repo,
		&aliasResolverStub{err: platform.ErrCommandNotFound},
		&snippetResolverStub{err: platform.ErrCommandNotFound},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"git": true}},
		explainapp.NewService(),
		&runnerStub{
			shell: "powershell",
			result: platform.ExecutionResult{
				ExitCode:  0,
				Stdout:    "## main",
				StartedAt: time.Now().UTC(),
				Duration:  20 * time.Millisecond,
			},
		},
		nil,
		nil,
		sessions,
		8,
	)

	session, plan, err := service.Start(context.Background(), "git status -sb", PlanOptions{ForceCommand: true})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if session.ID == 0 || plan.SessionID != session.ID {
		t.Fatalf("expected session id to be assigned, session=%d plan=%d", session.ID, plan.SessionID)
	}

	result, err := service.ExecutePlan(context.Background(), plan, RunSelection{SessionID: session.ID})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(result.Steps) != 1 {
		t.Fatalf("expected 1 executed step, got %d", len(result.Steps))
	}
	if repo.items[0].SessionID != session.ID {
		t.Fatalf("expected run to reference session %d, got %d", session.ID, repo.items[0].SessionID)
	}
	if sessions.records[session.ID].Status != sessionapp.StatusCompleted {
		t.Fatalf("expected completed session, got %q", sessions.records[session.ID].Status)
	}

	var sawPlan, sawRun bool
	for _, event := range sessions.events {
		if event.Type == "agent_plan" {
			sawPlan = true
		}
		if event.Type == "command_run" {
			sawRun = true
		}
	}
	if !sawPlan || !sawRun {
		t.Fatalf("expected plan and run timeline events, got %#v", sessions.events)
	}
}

func TestFixBuildsLocalRepairPlan(t *testing.T) {
	repo := &repoStub{
		items: []RunRecord{{
			ID:        1,
			Goal:      "check docker daemon",
			Command:   "docker ps",
			Source:    "shell",
			Status:    "failed",
			Shell:     "powershell",
			CWD:       "C:\\work",
			ExitCode:  1,
			Stderr:    "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?",
			CreatedAt: time.Now().UTC(),
		}},
	}
	service := NewService(
		repo,
		&aliasResolverStub{},
		&snippetResolverStub{},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"docker": true}},
		explainapp.NewService(),
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		nil,
		8,
	)

	repair, err := service.Fix(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("fix: %v", err)
	}
	if len(repair.Steps) == 0 {
		t.Fatalf("expected repair steps")
	}
	found := false
	for _, step := range repair.Steps {
		if step.Command == "docker info" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected docker info in repair steps, got %#v", repair.Steps)
	}
}
