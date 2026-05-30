package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	suggestapp "neoassist/internal/app/suggest"
	"neoassist/internal/platform"
)

func TestAssessCommandClassifiesReadOnlyWriteAndDestructive(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		risk     string
		category string
	}{
		{name: "read only", command: "git status -sb", risk: "low", category: "read"},
		{name: "write", command: "gofmt -w .", risk: "medium", category: "write"},
		{name: "destructive", command: "git reset --hard", risk: "high", category: "destructive"},
		{name: "deploy", command: "kubectl apply -f deploy.yaml", risk: "high", category: "deploy"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assessment := AssessCommand(test.command, DefaultApprovalPolicy())
			if assessment.Risk != test.risk {
				t.Fatalf("expected risk %q, got %q", test.risk, assessment.Risk)
			}
			if assessment.Category != test.category {
				t.Fatalf("expected category %q, got %q", test.category, assessment.Category)
			}
		})
	}
}

func TestAssessCommandAppliesPolicy(t *testing.T) {
	denied := AssessCommand("git reset --hard", ApprovalPolicy{
		Mode:         ApprovalFullAuto,
		DenyPatterns: []string{"git reset*"},
	})
	if !denied.Denied || denied.RequiresApproval {
		t.Fatalf("expected command to be denied without approval, got %#v", denied)
	}

	allowed := AssessCommand("gofmt -w .", ApprovalPolicy{
		Mode:          ApprovalSafeAuto,
		AllowPatterns: []string{"gofmt -w*"},
	})
	if !allowed.Allowed || allowed.RequiresApproval {
		t.Fatalf("expected command to be allowed without approval, got %#v", allowed)
	}
}

func TestExecutePlanRequiresApprovalForMediumRisk(t *testing.T) {
	repo := &repoStub{}
	service := NewService(
		repo,
		&aliasResolverStub{},
		&snippetResolverStub{},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"gofmt": true}},
		nil,
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		nil,
		8,
	)

	_, err := service.ExecutePlan(context.Background(), Plan{
		Mode:  "command",
		Goal:  "format",
		Shell: "powershell",
		Steps: []Step{{
			Command:  "gofmt -w .",
			Reason:   "Format files.",
			Source:   "test",
			Risk:     "medium",
			Runnable: true,
		}},
	}, RunSelection{})
	if !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("expected approval required, got %v", err)
	}
	if len(repo.items) != 0 {
		t.Fatalf("expected command not to run, saved runs=%d", len(repo.items))
	}
}

func TestExecutePlanApproverAllowsMediumRisk(t *testing.T) {
	repo := &repoStub{}
	service := NewService(
		repo,
		&aliasResolverStub{},
		&snippetResolverStub{},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"gofmt": true}},
		nil,
		&runnerStub{
			shell: "powershell",
			result: platform.ExecutionResult{
				ExitCode:    0,
				StartedAt:   time.Now().UTC(),
				CompletedAt: time.Now().UTC().Add(10 * time.Millisecond),
				Duration:    10 * time.Millisecond,
			},
		},
		nil,
		nil,
		nil,
		8,
	)

	_, err := service.ExecutePlan(context.Background(), Plan{
		Mode:  "command",
		Goal:  "format",
		Shell: "powershell",
		Steps: []Step{{
			Command:  "gofmt -w .",
			Reason:   "Format files.",
			Source:   "test",
			Risk:     "medium",
			Runnable: true,
		}},
	}, RunSelection{
		Approver: func(ctx context.Context, request ApprovalRequest) (ApprovalDecision, error) {
			return ApprovalDecision{Approved: true, Reason: "test approval"}, nil
		},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected command to run once, saved runs=%d", len(repo.items))
	}
}

func TestExecutePlanDenyPolicyBlocksFullAuto(t *testing.T) {
	repo := &repoStub{}
	service := NewService(
		repo,
		&aliasResolverStub{},
		&snippetResolverStub{},
		&suggesterStub{},
		&inspectorStub{commands: map[string]bool{"git": true}},
		nil,
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		nil,
		8,
	)

	_, err := service.ExecutePlan(context.Background(), Plan{
		Mode:  "command",
		Goal:  "reset",
		Shell: "powershell",
		Steps: []Step{{
			Command:  "git reset --hard",
			Reason:   "Reset files.",
			Source:   "test",
			Risk:     "high",
			Runnable: true,
		}},
	}, RunSelection{
		Approval: ApprovalPolicy{
			Mode:         ApprovalFullAuto,
			DenyPatterns: []string{"git reset*"},
		},
	})
	if !errors.Is(err, ErrCommandDeniedPolicy) {
		t.Fatalf("expected policy denial, got %v", err)
	}
	if len(repo.items) != 0 {
		t.Fatalf("expected command not to run, saved runs=%d", len(repo.items))
	}
}

func TestToolLoopBuildsToolCallsAndSessionPlan(t *testing.T) {
	sessions := newSessionStub()
	service := NewService(
		&repoStub{},
		&aliasResolverStub{err: platform.ErrCommandNotFound},
		&snippetResolverStub{err: platform.ErrCommandNotFound},
		&suggesterStub{items: []suggestapp.Suggestion{{
			Type:    "history",
			Name:    "docker",
			Command: "docker info",
			Reason:  "Recent successful Docker diagnostic.",
		}}},
		&inspectorStub{commands: map[string]bool{"docker": true}},
		nil,
		&runnerStub{shell: "powershell"},
		nil,
		nil,
		sessions,
		8,
	)

	report, err := service.ToolLoop(context.Background(), "check docker daemon", ToolLoopOptions{})
	if err != nil {
		t.Fatalf("tool loop: %v", err)
	}
	if report.SessionID == 0 || report.Plan.SessionID != report.SessionID {
		t.Fatalf("expected persisted session, report=%d plan=%d", report.SessionID, report.Plan.SessionID)
	}
	if len(report.Calls) < 3 {
		t.Fatalf("expected suggestion, plan, inspect, and risk calls, got %#v", report.Calls)
	}
	if report.Plan.Steps[0].Command != "docker info" {
		t.Fatalf("expected docker info plan, got %#v", report.Plan.Steps)
	}

	var sawToolLoop bool
	for _, event := range sessions.events {
		if event.Type == "tool_loop" {
			sawToolLoop = true
		}
	}
	if !sawToolLoop {
		t.Fatalf("expected tool_loop session event, got %#v", sessions.events)
	}
}

func TestToolCatalogIncludesExecutionBoundary(t *testing.T) {
	items := ToolCatalog()
	if len(items) == 0 {
		t.Fatalf("expected tool catalog entries")
	}
	foundExecute := false
	for _, item := range items {
		if item.Name == "agent.execute" && item.Mutates {
			foundExecute = true
			break
		}
	}
	if !foundExecute {
		t.Fatalf("expected mutating agent.execute tool in catalog, got %#v", items)
	}
}
