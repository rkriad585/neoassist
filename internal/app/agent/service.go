package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	aiapp "neoassist/internal/app/ai"
	aliasapp "neoassist/internal/app/alias"
	explainapp "neoassist/internal/app/explain"
	sessionapp "neoassist/internal/app/session"
	snippetapp "neoassist/internal/app/snippet"
	suggestapp "neoassist/internal/app/suggest"
	"neoassist/internal/logx"
	"neoassist/internal/platform"
)

var ErrPlanRequiresSelection = errors.New("plan contains multiple steps; choose a step or use run-all")

type AliasResolver interface {
	Get(ctx context.Context, name string) (aliasapp.Record, error)
	Resolve(ctx context.Context, name string, args []string) (aliasapp.Record, string, error)
}

type SnippetResolver interface {
	Get(ctx context.Context, name string) (snippetapp.Record, error)
	Resolve(ctx context.Context, name string, args []string) (snippetapp.Record, string, error)
}

type Suggester interface {
	Suggest(ctx context.Context, query string, limit int) ([]suggestapp.Suggestion, error)
}

type Inspector interface {
	Inspect(ctx context.Context, name string) (platform.CommandInspection, error)
	Candidates(ctx context.Context) ([]string, error)
}

type Explainer interface {
	Analyze(source, content string) explainapp.Report
}

type Runner interface {
	RunCaptured(ctx context.Context, command string, opts platform.ExecutionOptions) (platform.ExecutionResult, error)
	ShellName() string
}

type AIPlanner interface {
	Status() aiapp.Status
	PlanTerminalTask(ctx context.Context, input aiapp.TerminalPlanInput) (aiapp.TerminalPlan, error)
	RepairTerminalTask(ctx context.Context, input aiapp.TerminalRepairInput) (aiapp.TerminalRepair, error)
}

type Repository interface {
	SaveRun(ctx context.Context, record RunRecord) (RunRecord, error)
	GetRun(ctx context.Context, id int64) (RunRecord, error)
	ListRuns(ctx context.Context, limit int) ([]RunRecord, error)
}

type SessionRecorder interface {
	Create(ctx context.Context, title, objective, shell, cwd string) (sessionapp.Record, error)
	Get(ctx context.Context, id int64) (sessionapp.Record, error)
	Complete(ctx context.Context, id int64, failed bool) error
	AddEvent(ctx context.Context, sessionID int64, eventType, summary string, payload any) (sessionapp.Event, error)
}

type HistoryRecorder interface {
	Record(ctx context.Context, command, shell string, exitCode int, note string) error
}

type Step struct {
	Command  string
	Reason   string
	Source   string
	Risk     string
	Runnable bool
}

type Plan struct {
	SessionID  int64
	Mode       string
	Goal       string
	Shell      string
	CWD        string
	Summary    string
	Confidence string
	Warnings   []string
	Steps      []Step
	UsedAI     bool
}

type PlanOptions struct {
	SessionID        int64
	WorkingDirectory string
	AllowAI          bool
	ForceCommand     bool
}

type RunRecord struct {
	ID        int64
	SessionID int64
	Goal      string
	Command   string
	Source    string
	Status    string
	Shell     string
	CWD       string
	ExitCode  int
	Duration  time.Duration
	Summary   string
	Stdout    string
	Stderr    string
	CreatedAt time.Time
}

type RunSelection struct {
	SessionID        int64
	StepIndex        int
	RunAll           bool
	ContinueOnError  bool
	WorkingDirectory string
	Approval         ApprovalPolicy
	Approver         Approver
	Stdout           io.Writer
	Stderr           io.Writer
}

type ExecutedStep struct {
	Step   Step
	Result platform.ExecutionResult
	Record RunRecord
}

type RunResult struct {
	Plan  Plan
	Steps []ExecutedStep
}

type RepairPlan struct {
	Run      RunRecord
	Summary  string
	Causes   []string
	Warnings []string
	Steps    []Step
	UsedAI   bool
}

type ToolDefinition struct {
	Name        string
	Description string
	Mutates     bool
}

type ToolCall struct {
	Name     string
	Input    string
	Summary  string
	Results  []string
	Duration time.Duration
}

type ToolLoopOptions struct {
	SessionID        int64
	WorkingDirectory string
	AllowAI          bool
	ForceCommand     bool
	MaxToolCalls     int
}

type ToolLoopReport struct {
	SessionID int64
	Goal      string
	Summary   string
	Calls     []ToolCall
	Plan      Plan
	Warnings  []string
	UsedAI    bool
}

type Service struct {
	repo            Repository
	aliases         AliasResolver
	snippets        SnippetResolver
	suggestions     Suggester
	inspector       Inspector
	explainer       Explainer
	runner          Runner
	ai              AIPlanner
	history         HistoryRecorder
	sessions        SessionRecorder
	suggestionLimit int
}

func NewService(repo Repository, aliases AliasResolver, snippets SnippetResolver, suggestions Suggester, inspector Inspector, explainer Explainer, runner Runner, ai AIPlanner, history HistoryRecorder, sessions SessionRecorder, suggestionLimit int) *Service {
	if suggestionLimit <= 0 {
		suggestionLimit = 8
	}
	return &Service{
		repo:            repo,
		aliases:         aliases,
		snippets:        snippets,
		suggestions:     suggestions,
		inspector:       inspector,
		explainer:       explainer,
		runner:          runner,
		ai:              ai,
		history:         history,
		sessions:        sessions,
		suggestionLimit: suggestionLimit,
	}
}

func ToolCatalog() []ToolDefinition {
	return []ToolDefinition{
		{Name: "suggest.search", Description: "Search aliases, snippets, and successful command history for goal-relevant commands.", Mutates: false},
		{Name: "agent.plan", Description: "Build a validated terminal plan from local context and optional structured AI output.", Mutates: false},
		{Name: "shell.inspect", Description: "Check whether planned command executables resolve in the active shell.", Mutates: false},
		{Name: "risk.assess", Description: "Classify planned commands as read, write, network, deploy, or destructive.", Mutates: false},
		{Name: "agent.execute", Description: "Execute approved plan steps through the configured shell with captured output.", Mutates: true},
		{Name: "agent.repair", Description: "Analyze captured failures and produce repair commands.", Mutates: false},
	}
}

func (s *Service) Plan(ctx context.Context, goal string, options PlanOptions) (Plan, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return Plan{}, fmt.Errorf("goal is required")
	}

	cwd := normalizeWorkingDirectory(options.WorkingDirectory)
	if options.ForceCommand {
		plan, err := s.planCommand(ctx, goal, cwd)
		if err != nil {
			return Plan{}, err
		}
		plan.SessionID = options.SessionID
		return plan, nil
	}

	if direct, ok, err := s.maybeDirectCommandPlan(ctx, goal, cwd); err != nil {
		return Plan{}, err
	} else if ok {
		direct.SessionID = options.SessionID
		return direct, nil
	}

	suggestions, err := s.suggestions.Suggest(ctx, goal, s.suggestionLimit)
	if err != nil {
		return Plan{}, err
	}
	suggestions = filterSuggestions(goal, suggestions)

	local := s.localGoalPlan(ctx, goal, cwd, suggestions)
	local.SessionID = options.SessionID
	if options.AllowAI && s.aiReady() {
		aiPlan, err := s.ai.PlanTerminalTask(ctx, aiapp.TerminalPlanInput{
			Goal:             goal,
			Shell:            s.runner.ShellName(),
			WorkingDirectory: cwd,
			Suggestions:      suggestions,
		})
		if err != nil {
			logx.Warnf("agent AI planning unavailable: %v", err)
			local.Warnings = append(local.Warnings, "AI planning was unavailable; using local command planning.")
		} else {
			merged := s.mergeAIPlan(ctx, local, aiPlan)
			if len(merged.Steps) > 0 {
				return merged, nil
			}
		}
	}

	if len(local.Steps) == 0 {
		return Plan{}, fmt.Errorf("no runnable command plan matched %q", goal)
	}
	return local, nil
}

func (s *Service) Start(ctx context.Context, goal string, options PlanOptions) (sessionapp.Record, Plan, error) {
	plan, err := s.Plan(ctx, goal, options)
	if err != nil {
		return sessionapp.Record{}, Plan{}, err
	}
	record, err := s.ensureSession(ctx, plan, plan.SessionID)
	if err != nil {
		return sessionapp.Record{}, Plan{}, err
	}
	plan.SessionID = record.ID
	s.recordPlanEvents(ctx, plan)
	return record, plan, nil
}

func (s *Service) ToolLoop(ctx context.Context, goal string, options ToolLoopOptions) (ToolLoopReport, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return ToolLoopReport{}, fmt.Errorf("goal is required")
	}
	maxCalls := options.MaxToolCalls
	if maxCalls <= 0 {
		maxCalls = 6
	}
	cwd := normalizeWorkingDirectory(options.WorkingDirectory)
	report := ToolLoopReport{
		Goal:    goal,
		Summary: "NeoAssist gathered local tool context, built a command plan, and classified command risk before execution.",
	}
	addCall := func(name, input, summary string, started time.Time, results []string) {
		if len(report.Calls) >= maxCalls {
			return
		}
		report.Calls = append(report.Calls, ToolCall{
			Name:     name,
			Input:    strings.TrimSpace(input),
			Summary:  strings.TrimSpace(summary),
			Results:  compactToolResults(results),
			Duration: time.Since(started),
		})
	}

	if s.suggestions != nil && !options.ForceCommand {
		started := time.Now()
		items, err := s.suggestions.Suggest(ctx, goal, s.suggestionLimit)
		if err != nil {
			report.Warnings = append(report.Warnings, fmt.Sprintf("suggest.search failed: %v", err))
		} else {
			items = filterSuggestions(goal, items)
			addCall("suggest.search", goal, fmt.Sprintf("Found %d relevant local suggestion(s).", len(items)), started, suggestionToolResults(items))
		}
	}

	started := time.Now()
	plan, err := s.Plan(ctx, goal, PlanOptions{
		SessionID:        options.SessionID,
		WorkingDirectory: cwd,
		AllowAI:          options.AllowAI,
		ForceCommand:     options.ForceCommand,
	})
	if err != nil {
		report.Warnings = dedupeStrings(report.Warnings)
		return report, err
	}
	addCall("agent.plan", goal, fmt.Sprintf("Built %d step plan with %s confidence.", len(plan.Steps), plan.Confidence), started, planToolResults(plan))

	if s.inspector != nil {
		started = time.Now()
		addCall("shell.inspect", plan.Shell, "Inspected executables referenced by the planned commands.", started, s.inspectPlanCommands(ctx, plan))
	}

	started = time.Now()
	addCall("risk.assess", NormalizeApprovalMode(DefaultApprovalPolicy().Mode), "Classified every planned command before execution.", started, riskToolResults(plan))

	if s.sessions != nil {
		record, err := s.ensureSession(ctx, plan, options.SessionID)
		if err != nil {
			return report, err
		}
		plan.SessionID = record.ID
		report.SessionID = record.ID
		s.recordPlanEvents(ctx, plan)
	}
	report.Plan = plan
	report.UsedAI = plan.UsedAI
	report.Warnings = dedupeStrings(append(report.Warnings, plan.Warnings...))
	s.recordToolLoopEvent(ctx, report)
	return report, nil
}

func (s *Service) ensureSession(ctx context.Context, plan Plan, sessionID int64) (sessionapp.Record, error) {
	if s.sessions == nil {
		return sessionapp.Record{}, fmt.Errorf("session storage is not configured")
	}
	if sessionID > 0 {
		return s.sessions.Get(ctx, sessionID)
	}
	return s.sessions.Create(ctx, planTitle(plan), plan.Goal, plan.Shell, plan.CWD)
}

func (s *Service) recordPlanEvents(ctx context.Context, plan Plan) {
	if s.sessions == nil || plan.SessionID == 0 {
		return
	}
	_, _ = s.sessions.AddEvent(ctx, plan.SessionID, "user_prompt", plan.Goal, map[string]any{
		"goal": plan.Goal,
		"cwd":  plan.CWD,
	})
	_, _ = s.sessions.AddEvent(ctx, plan.SessionID, "agent_plan", plan.Summary, map[string]any{
		"mode":       plan.Mode,
		"confidence": plan.Confidence,
		"used_ai":    plan.UsedAI,
		"warnings":   plan.Warnings,
		"steps":      planStepsPayload(plan.Steps),
	})
}

func (s *Service) recordRunEvent(ctx context.Context, sessionID int64, stepNumber int, record RunRecord) {
	if s.sessions == nil || sessionID == 0 {
		return
	}
	_, _ = s.sessions.AddEvent(ctx, sessionID, "command_run", record.Summary, map[string]any{
		"run_id":      record.ID,
		"step":        stepNumber,
		"command":     record.Command,
		"source":      record.Source,
		"status":      record.Status,
		"exit_code":   record.ExitCode,
		"duration_ms": record.Duration.Milliseconds(),
	})
}

func (s *Service) recordRepairEvent(ctx context.Context, repair RepairPlan) {
	if s.sessions == nil || repair.Run.SessionID == 0 {
		return
	}
	_, _ = s.sessions.AddEvent(ctx, repair.Run.SessionID, "repair_plan", repair.Summary, map[string]any{
		"run_id":   repair.Run.ID,
		"used_ai":  repair.UsedAI,
		"causes":   repair.Causes,
		"warnings": repair.Warnings,
		"steps":    planStepsPayload(repair.Steps),
	})
}

func (s *Service) recordToolLoopEvent(ctx context.Context, report ToolLoopReport) {
	if s.sessions == nil || report.SessionID == 0 {
		return
	}
	calls := make([]map[string]any, 0, len(report.Calls))
	for _, call := range report.Calls {
		calls = append(calls, map[string]any{
			"name":        call.Name,
			"input":       call.Input,
			"summary":     call.Summary,
			"results":     call.Results,
			"duration_ms": call.Duration.Milliseconds(),
		})
	}
	_, _ = s.sessions.AddEvent(ctx, report.SessionID, "tool_loop", report.Summary, map[string]any{
		"goal":     report.Goal,
		"used_ai":  report.UsedAI,
		"warnings": report.Warnings,
		"calls":    calls,
	})
}

func (s *Service) recordApprovalEvent(ctx context.Context, sessionID int64, eventType string, request ApprovalRequest, decision ApprovalDecision) {
	if s.sessions == nil || sessionID == 0 {
		return
	}
	_, _ = s.sessions.AddEvent(ctx, sessionID, eventType, request.Step.Command, map[string]any{
		"step":              request.StepIndex,
		"command":           request.Step.Command,
		"risk":              request.Assessment.Risk,
		"category":          request.Assessment.Category,
		"approval_mode":     request.Assessment.ApprovalMode,
		"requires_approval": request.Assessment.RequiresApproval,
		"approved":          decision.Approved,
		"reason":            decision.Reason,
		"reasons":           request.Assessment.Reasons,
		"matched_pattern":   request.Assessment.MatchedPattern,
	})
}

func (s *Service) ExecutePlan(ctx context.Context, plan Plan, selection RunSelection) (RunResult, error) {
	if len(plan.Steps) == 0 {
		return RunResult{Plan: plan}, fmt.Errorf("plan has no steps")
	}

	steps, err := selectSteps(plan.Steps, selection)
	if err != nil {
		return RunResult{Plan: plan}, err
	}

	cwd := normalizeWorkingDirectory(selection.WorkingDirectory)
	if cwd == "" {
		cwd = plan.CWD
	}
	sessionID := selection.SessionID
	if sessionID == 0 {
		sessionID = plan.SessionID
	}
	if sessionID == 0 && s.sessions != nil {
		record, err := s.ensureSession(ctx, plan, 0)
		if err != nil {
			return RunResult{Plan: plan}, err
		}
		sessionID = record.ID
		plan.SessionID = sessionID
		s.recordPlanEvents(ctx, plan)
	}

	result := RunResult{Plan: plan}
	failed := false
	policy := NormalizeApprovalPolicy(selection.Approval)
	for _, indexed := range steps {
		step := indexed.Step
		if !step.Runnable {
			return result, fmt.Errorf("selected step %d is not runnable: %s", indexed.Index+1, step.Command)
		}
		assessment := AssessCommand(step.Command, policy)
		step.Risk = assessment.Risk
		request := ApprovalRequest{
			StepIndex:  indexed.Index + 1,
			Step:       step,
			Assessment: assessment,
		}
		if assessment.Denied {
			decision := ApprovalDecision{Approved: false, Reason: "Denied by policy."}
			s.recordApprovalEvent(ctx, sessionID, "command_blocked", request, decision)
			return result, fmt.Errorf("%w: %s matched %q", ErrCommandDeniedPolicy, step.Command, assessment.MatchedPattern)
		}
		if assessment.RequiresApproval {
			if selection.Approver == nil {
				s.recordApprovalEvent(ctx, sessionID, "approval_required", request, ApprovalDecision{Approved: false, Reason: "No approval handler was available."})
				return result, fmt.Errorf("%w: %s is %s risk", ErrApprovalRequired, step.Command, assessment.Risk)
			}
			decision, err := selection.Approver(ctx, request)
			if err != nil {
				s.recordApprovalEvent(ctx, sessionID, "approval_error", request, ApprovalDecision{Approved: false, Reason: err.Error()})
				return result, err
			}
			if !decision.Approved {
				if decision.Reason == "" {
					decision.Reason = "Denied by operator."
				}
				s.recordApprovalEvent(ctx, sessionID, "approval_denied", request, decision)
				return result, fmt.Errorf("%w: %s", ErrApprovalDenied, step.Command)
			}
			s.recordApprovalEvent(ctx, sessionID, "approval_granted", request, decision)
		}

		execResult, execErr := s.runner.RunCaptured(ctx, step.Command, platform.ExecutionOptions{
			Dir:    cwd,
			Stdout: selection.Stdout,
			Stderr: selection.Stderr,
		})
		record := RunRecord{
			SessionID: sessionID,
			Goal:      plan.Goal,
			Command:   step.Command,
			Source:    step.Source,
			Status:    statusFromExecution(execResult, execErr),
			Shell:     s.runner.ShellName(),
			CWD:       cwd,
			ExitCode:  execResult.ExitCode,
			Duration:  execResult.Duration,
			Summary:   firstNonEmpty(step.Reason, plan.Summary),
			Stdout:    execResult.Stdout,
			Stderr:    execResult.Stderr,
			CreatedAt: execResult.StartedAt,
		}
		if s.repo != nil {
			saved, saveErr := s.repo.SaveRun(ctx, record)
			if saveErr != nil {
				return result, saveErr
			}
			record = saved
		}
		if s.history != nil {
			_ = s.history.Record(ctx, step.Command, s.runner.ShellName(), execResult.ExitCode, "agent:"+plan.Mode)
		}
		s.recordRunEvent(ctx, sessionID, indexed.Index+1, record)

		result.Steps = append(result.Steps, ExecutedStep{
			Step:   step,
			Result: execResult,
			Record: record,
		})
		if execErr != nil && !selection.ContinueOnError {
			failed = true
			if s.sessions != nil {
				_ = s.sessions.Complete(ctx, sessionID, true)
			}
			return result, execErr
		}
		if execErr != nil {
			failed = true
		}
	}
	if s.sessions != nil {
		_ = s.sessions.Complete(ctx, sessionID, failed)
	}
	return result, nil
}

func (s *Service) Fix(ctx context.Context, runID int64, allowAI bool) (RepairPlan, error) {
	run, err := s.lookupRun(ctx, runID)
	if err != nil {
		return RepairPlan{}, err
	}

	output := strings.TrimSpace(strings.Join([]string{run.Stderr, run.Stdout}, "\n"))
	report := s.explainer.Analyze(fmt.Sprintf("agent-run-%d", run.ID), output)

	repair := RepairPlan{
		Run:      run,
		Summary:  firstNonEmpty(summaryFromReport(report), "The last agent command failed and needs diagnosis."),
		Causes:   issueTitles(report),
		Warnings: []string{},
		Steps:    s.localRepairSteps(run, report),
	}

	if allowAI && s.aiReady() {
		aiRepair, err := s.ai.RepairTerminalTask(ctx, aiapp.TerminalRepairInput{
			Goal:             run.Goal,
			Command:          run.Command,
			Shell:            run.Shell,
			WorkingDirectory: run.CWD,
			ExitCode:         run.ExitCode,
			Stdout:           run.Stdout,
			Stderr:           run.Stderr,
		})
		if err != nil {
			logx.Warnf("agent AI repair unavailable: %v", err)
			repair.Warnings = append(repair.Warnings, "AI repair planning was unavailable; using local diagnostics.")
		} else {
			repair = s.mergeAIRepair(ctx, repair, aiRepair)
		}
	}

	if len(repair.Steps) == 0 {
		repair.Warnings = append(repair.Warnings, "No direct repair commands were validated from the captured failure output.")
	}
	s.recordRepairEvent(ctx, repair)
	return repair, nil
}

func (s *Service) ListRuns(ctx context.Context, limit int) ([]RunRecord, error) {
	if s.repo == nil {
		return nil, fmt.Errorf("agent run storage is not configured")
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListRuns(ctx, limit)
}

func (s *Service) GetRun(ctx context.Context, id int64) (RunRecord, error) {
	if s.repo == nil {
		return RunRecord{}, fmt.Errorf("agent run storage is not configured")
	}
	return s.repo.GetRun(ctx, id)
}

func (s *Service) lookupRun(ctx context.Context, runID int64) (RunRecord, error) {
	if s.repo == nil {
		return RunRecord{}, fmt.Errorf("agent run storage is not configured")
	}
	if runID > 0 {
		return s.repo.GetRun(ctx, runID)
	}
	items, err := s.repo.ListRuns(ctx, 1)
	if err != nil {
		return RunRecord{}, err
	}
	if len(items) == 0 {
		return RunRecord{}, fmt.Errorf("no previous agent runs were found")
	}
	return items[0], nil
}

func (s *Service) planCommand(ctx context.Context, command, cwd string) (Plan, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return Plan{}, fmt.Errorf("command is required")
	}

	resolved, source, warning, err := s.resolveDirectCommand(ctx, command)
	if err != nil {
		return Plan{}, err
	}

	step := Step{
		Command:  resolved,
		Reason:   "Execute the requested shell command.",
		Source:   source,
		Risk:     riskForCommand(resolved),
		Runnable: true,
	}
	if validWarnings := s.validateStep(ctx, &step); len(validWarnings) > 0 {
		if warning != "" {
			validWarnings = append([]string{warning}, validWarnings...)
		}
		return Plan{
			Mode:       "command",
			Goal:       command,
			Shell:      s.runner.ShellName(),
			CWD:        cwd,
			Summary:    "The input was treated as a direct command.",
			Confidence: "high",
			Warnings:   dedupeStrings(validWarnings),
			Steps:      []Step{step},
		}, nil
	}
	warnings := []string{}
	if warning != "" {
		warnings = append(warnings, warning)
	}
	return Plan{
		Mode:       "command",
		Goal:       command,
		Shell:      s.runner.ShellName(),
		CWD:        cwd,
		Summary:    "The input was treated as a direct command.",
		Confidence: "high",
		Warnings:   warnings,
		Steps:      []Step{step},
	}, nil
}

func (s *Service) maybeDirectCommandPlan(ctx context.Context, goal, cwd string) (Plan, bool, error) {
	if !looksLikeCommandText(goal) {
		return Plan{}, false, nil
	}
	plan, err := s.planCommand(ctx, goal, cwd)
	if err != nil {
		return Plan{}, false, nil
	}
	return plan, true, nil
}

func (s *Service) localGoalPlan(ctx context.Context, goal, cwd string, suggestions []suggestapp.Suggestion) Plan {
	steps := make([]Step, 0, len(suggestions)+4)
	warnings := make([]string, 0)

	for _, item := range suggestions {
		step := Step{
			Command:  strings.TrimSpace(item.Command),
			Reason:   firstNonEmpty(item.Reason, item.Detail),
			Source:   item.Type,
			Risk:     riskForCommand(item.Command),
			Runnable: true,
		}
		if step.Command == "" {
			continue
		}
		warnings = append(warnings, s.validateStep(ctx, &step)...)
		steps = append(steps, step)
	}

	for _, step := range heuristicSteps(goal, s.runner.ShellName()) {
		copyStep := step
		warnings = append(warnings, s.validateStep(ctx, &copyStep)...)
		steps = append(steps, copyStep)
	}

	steps = dedupeSteps(steps)
	sort.SliceStable(steps, func(i, j int) bool {
		if steps[i].Runnable == steps[j].Runnable {
			return stepRank(steps[i]) < stepRank(steps[j])
		}
		return steps[i].Runnable
	})

	if len(steps) > 5 {
		steps = steps[:5]
	}

	summary := "NeoAssist built a local command plan from aliases, snippets, history, and known terminal workflows."
	if len(steps) == 1 {
		summary = "NeoAssist found a single strong command candidate for this goal."
	}
	confidence := "medium"
	if len(steps) > 0 && steps[0].Source != "heuristic" {
		confidence = "high"
	}
	if countRunnableSteps(steps) == 0 {
		summary = "NeoAssist found candidate commands for this goal, but none of them are runnable in the current shell yet."
		confidence = "low"
	} else if !steps[0].Runnable {
		confidence = "low"
	}

	return Plan{
		Mode:       "goal",
		Goal:       goal,
		Shell:      s.runner.ShellName(),
		CWD:        cwd,
		Summary:    summary,
		Confidence: confidence,
		Warnings:   dedupeStrings(warnings),
		Steps:      steps,
	}
}

func (s *Service) mergeAIPlan(ctx context.Context, local Plan, aiPlan aiapp.TerminalPlan) Plan {
	steps := make([]Step, 0, len(aiPlan.Steps)+len(local.Steps))
	warnings := append([]string{}, local.Warnings...)
	warnings = append(warnings, aiPlan.Warnings...)

	for _, item := range aiPlan.Steps {
		step := Step{
			Command:  item.Command,
			Reason:   item.Reason,
			Source:   "ai",
			Risk:     normalizeRisk(item.Risk),
			Runnable: true,
		}
		warnings = append(warnings, s.validateStep(ctx, &step)...)
		if step.Runnable {
			steps = append(steps, step)
		}
	}

	steps = append(steps, local.Steps...)
	steps = dedupeSteps(steps)
	if len(steps) > 5 {
		steps = steps[:5]
	}

	local.Steps = steps
	local.Warnings = dedupeStrings(warnings)
	local.UsedAI = true
	local.Confidence = normalizeConfidence(aiPlan.Confidence)
	local.Summary = firstNonEmpty(aiPlan.Summary, local.Summary)
	return local
}

func (s *Service) mergeAIRepair(ctx context.Context, local RepairPlan, aiRepair aiapp.TerminalRepair) RepairPlan {
	steps := make([]Step, 0, len(aiRepair.Steps)+len(local.Steps))
	warnings := append([]string{}, local.Warnings...)
	warnings = append(warnings, aiRepair.Warnings...)
	causes := append([]string{}, local.Causes...)
	causes = append(causes, aiRepair.Causes...)

	for _, item := range aiRepair.Steps {
		step := Step{
			Command:  item.Command,
			Reason:   item.Reason,
			Source:   "ai-repair",
			Risk:     normalizeRisk(item.Risk),
			Runnable: true,
		}
		warnings = append(warnings, s.validateStep(ctx, &step)...)
		if step.Runnable {
			steps = append(steps, step)
		}
	}

	steps = append(steps, local.Steps...)
	local.Summary = firstNonEmpty(aiRepair.Summary, local.Summary)
	local.Causes = dedupeStrings(causes)
	local.Warnings = dedupeStrings(warnings)
	local.Steps = dedupeSteps(steps)
	local.UsedAI = true
	return local
}

func (s *Service) resolveDirectCommand(ctx context.Context, command string) (resolved string, source string, warning string, err error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", "", "", fmt.Errorf("command is required")
	}

	tokens := strings.Fields(command)
	if len(tokens) == 0 {
		return "", "", "", fmt.Errorf("command is required")
	}
	name := tokens[0]
	args := tokens[1:]

	if s.aliases != nil {
		if _, resolvedAlias, aliasErr := s.aliases.Resolve(ctx, name, args); aliasErr == nil {
			return resolvedAlias, "alias", "", nil
		}
	}
	if s.snippets != nil {
		if _, resolvedSnippet, snippetErr := s.snippets.Resolve(ctx, name, args); snippetErr == nil {
			return resolvedSnippet, "snippet", "", nil
		}
	}

	if s.inspector != nil {
		if _, inspectErr := s.inspector.Inspect(ctx, name); inspectErr == nil {
			return command, "shell", "", nil
		}
		if s.hasExactCandidate(ctx, name) {
			return command, "shell", "", nil
		}
		if suggestion := s.closestCandidate(ctx, name); suggestion != "" {
			return "", "", "", fmt.Errorf("command %q was not found in %s. Closest match: %q", name, s.runner.ShellName(), suggestion)
		}
	}

	if looksLikePath(name) || strings.ContainsAny(command, "|><") {
		return command, "shell", "NeoAssist could not validate the command name locally, but it looks like an explicit shell command.", nil
	}
	return "", "", "", fmt.Errorf("command %q was not found in %s", name, s.runner.ShellName())
}

func (s *Service) validateStep(ctx context.Context, step *Step) []string {
	if step == nil {
		return nil
	}
	step.Command = strings.TrimSpace(step.Command)
	if step.Command == "" {
		step.Runnable = false
		return []string{"Skipped an empty step returned by the planner."}
	}
	if containsTemplatePlaceholder(step.Command) {
		step.Runnable = false
		return []string{fmt.Sprintf("Command requires manual input before it can run: %s", step.Command)}
	}
	step.Risk = maxRisk(step.Risk, riskForCommand(step.Command))

	tokens := strings.Fields(step.Command)
	if len(tokens) == 0 {
		step.Runnable = false
		return []string{"Skipped a malformed step returned by the planner."}
	}
	name := tokens[0]
	if looksLikePath(name) || strings.HasPrefix(name, ".\\") || strings.HasPrefix(name, "./") {
		step.Runnable = true
		return nil
	}

	if s.inspector == nil {
		return nil
	}
	if _, err := s.inspector.Inspect(ctx, name); err == nil {
		step.Runnable = true
		return nil
	}
	if s.hasExactCandidate(ctx, name) {
		step.Runnable = true
		return []string{fmt.Sprintf("NeoAssist accepted %q from the active shell candidate list because deep inspection was unavailable.", name)}
	}
	step.Runnable = false
	if suggestion := s.closestCandidate(ctx, name); suggestion != "" {
		return []string{fmt.Sprintf("Planner suggested %q, but it is not available locally. Closest installed command: %q", name, suggestion)}
	}
	return []string{fmt.Sprintf("Planner suggested %q, but it is not available in the current shell.", name)}
}

func (s *Service) inspectPlanCommands(ctx context.Context, plan Plan) []string {
	results := make([]string, 0, len(plan.Steps))
	seen := make(map[string]struct{})
	for _, step := range plan.Steps {
		name := firstToken(step.Command)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		inspection, err := s.inspector.Inspect(ctx, name)
		if err != nil {
			if s.hasExactCandidate(ctx, name) {
				results = append(results, fmt.Sprintf("%s: accepted from shell candidate list", name))
				continue
			}
			results = append(results, fmt.Sprintf("%s: unavailable (%v)", name, err))
			continue
		}
		results = append(results, fmt.Sprintf("%s: %s in %s", inspection.Name, inspection.Kind, inspection.Shell))
	}
	if len(results) == 0 {
		return []string{"No executable command names were available to inspect."}
	}
	return results
}

func (s *Service) closestCandidate(ctx context.Context, name string) string {
	if s.inspector == nil {
		return ""
	}
	candidates, err := s.inspector.Candidates(ctx)
	if err != nil {
		return ""
	}
	bestName := ""
	bestScore := 0
	for _, candidate := range candidates {
		score := similarityScore(name, candidate)
		if score > bestScore {
			bestScore = score
			bestName = candidate
		}
	}
	if bestScore < 70 {
		return ""
	}
	return bestName
}

func (s *Service) hasExactCandidate(ctx context.Context, name string) bool {
	if s.inspector == nil {
		return false
	}
	candidates, err := s.inspector.Candidates(ctx)
	if err != nil {
		return false
	}
	for _, candidate := range candidates {
		if strings.EqualFold(strings.TrimSpace(candidate), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func (s *Service) aiReady() bool {
	if s.ai == nil {
		return false
	}
	status := s.ai.Status()
	switch strings.ToLower(strings.TrimSpace(status.Provider)) {
	case "ollama":
		return strings.TrimSpace(status.BaseURL) != ""
	default:
		return status.APIKeyPresent
	}
}

func (s *Service) localRepairSteps(run RunRecord, report explainapp.Report) []Step {
	steps := make([]Step, 0, 4)
	for _, issue := range report.Issues {
		for _, command := range extractCommands(issue.Fixes) {
			steps = append(steps, Step{
				Command:  command,
				Reason:   issue.Title,
				Source:   "diagnostic",
				Risk:     "low",
				Runnable: !containsTemplatePlaceholder(command),
			})
		}
	}

	if len(steps) == 0 {
		for _, fallback := range fallbackRepairCommands(run) {
			steps = append(steps, fallback)
		}
	}
	return dedupeSteps(steps)
}

func summaryFromReport(report explainapp.Report) string {
	if len(report.Issues) == 0 {
		return ""
	}
	return report.Issues[0].Summary
}

func issueTitles(report explainapp.Report) []string {
	items := make([]string, 0, len(report.Issues))
	for _, issue := range report.Issues {
		items = append(items, issue.Title)
	}
	return dedupeStrings(items)
}

func extractCommands(values []string) []string {
	commands := make([]string, 0)
	for _, value := range values {
		for {
			start := strings.Index(value, "`")
			if start < 0 {
				break
			}
			rest := value[start+1:]
			end := strings.Index(rest, "`")
			if end < 0 {
				break
			}
			command := strings.TrimSpace(rest[:end])
			if command != "" {
				commands = append(commands, command)
			}
			value = rest[end+1:]
		}
	}
	return dedupeStrings(commands)
}

func fallbackRepairCommands(run RunRecord) []Step {
	if strings.Contains(strings.ToLower(run.Command), "docker") {
		return []Step{{
			Command:  "docker info",
			Reason:   "Check Docker daemon availability and active context.",
			Source:   "fallback",
			Risk:     "low",
			Runnable: true,
		}}
	}
	if strings.Contains(strings.ToLower(run.Command), "git") {
		return []Step{{
			Command:  "git status -sb",
			Reason:   "Check the current Git repository state before retrying.",
			Source:   "fallback",
			Risk:     "low",
			Runnable: true,
		}}
	}
	if strings.HasPrefix(strings.ToLower(run.Shell), "power") {
		return []Step{{
			Command:  "Get-Command " + firstToken(run.Command),
			Reason:   "Confirm whether the failing executable resolves in the current PowerShell session.",
			Source:   "fallback",
			Risk:     "low",
			Runnable: true,
		}}
	}
	return []Step{{
		Command:  "which " + firstToken(run.Command),
		Reason:   "Confirm whether the failing executable resolves in the current shell session.",
		Source:   "fallback",
		Risk:     "low",
		Runnable: true,
	}}
}

type indexedStep struct {
	Index int
	Step  Step
}

func selectSteps(steps []Step, selection RunSelection) ([]indexedStep, error) {
	if selection.StepIndex > 0 {
		index := selection.StepIndex - 1
		if index < 0 || index >= len(steps) {
			return nil, fmt.Errorf("step %d is out of range", selection.StepIndex)
		}
		return []indexedStep{{Index: index, Step: steps[index]}}, nil
	}

	if len(steps) == 1 {
		return []indexedStep{{Index: 0, Step: steps[0]}}, nil
	}
	if !selection.RunAll {
		return nil, ErrPlanRequiresSelection
	}

	items := make([]indexedStep, 0, len(steps))
	for index, step := range steps {
		if step.Runnable {
			items = append(items, indexedStep{Index: index, Step: step})
		}
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("plan has no runnable steps")
	}
	return items, nil
}

func heuristicSteps(goal, shell string) []Step {
	normalized := normalize(goal)
	items := make([]Step, 0, 4)
	add := func(command, reason string) {
		if strings.TrimSpace(command) == "" {
			return
		}
		items = append(items, Step{
			Command:  command,
			Reason:   reason,
			Source:   "heuristic",
			Risk:     riskForCommand(command),
			Runnable: true,
		})
	}

	switch {
	case hasAll(normalized, "docker", "status"), hasAll(normalized, "docker", "daemon"), hasAll(normalized, "docker", "connect"):
		add("docker info", "Check whether Docker is reachable before attempting other container commands.")
	case hasAll(normalized, "git", "status"):
		add("git status -sb", "Inspect the current repository state with a concise status view.")
	case hasAll(normalized, "git", "conflict"), hasAll(normalized, "merge", "conflict"):
		add("git status -sb", "See whether Git has unresolved merge conflicts.")
		add("git diff --name-only --diff-filter=U", "List only files that still have unresolved merge markers.")
	case hasAll(normalized, "go", "test"):
		add("go test ./...", "Run the Go test suite for the current module.")
	case hasAll(normalized, "go", "format"), hasAll(normalized, "format", "golang"):
		add("gofmt -w .", "Format Go source files in the current directory tree.")
	case hasAll(normalized, "python", "venv"), hasAll(normalized, "create", "venv"), hasAll(normalized, "virtualenv", ""):
		add("python -m venv .venv", "Create a local Python virtual environment in the current directory.")
	case hasAll(normalized, "npm", "install"), hasAll(normalized, "install", "dependencies"):
		add("npm install", "Install Node dependencies declared in package.json.")
	case hasAll(normalized, "current", "directory"), hasAll(normalized, "working", "directory"):
		add(shellCommandFor(shell, "Get-Location", "pwd"), "Show the current working directory.")
	case hasAll(normalized, "list", "files"), hasAll(normalized, "show", "files"):
		add(shellCommandFor(shell, "Get-ChildItem -Force", "ls -la"), "List files in the current working directory, including hidden entries.")
	}

	return dedupeSteps(items)
}

func filterSuggestions(goal string, items []suggestapp.Suggestion) []suggestapp.Suggestion {
	goalTokens := strings.Fields(normalize(goal))
	if len(goalTokens) == 0 {
		return items
	}

	filtered := make([]suggestapp.Suggestion, 0, len(items))
	for _, item := range items {
		if suggestionMatchesGoal(goalTokens, item) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func suggestionMatchesGoal(tokens []string, item suggestapp.Suggestion) bool {
	if len(tokens) == 0 {
		return true
	}
	combined := normalize(strings.Join([]string{item.Name, item.Command, item.Detail, item.Reason}, " "))
	if combined == "" {
		return false
	}
	matches := 0
	for _, token := range tokens {
		if strings.Contains(combined, token) {
			matches++
		}
	}
	if matches == 0 {
		return false
	}
	if item.Type == "history" && matches < 2 && len(tokens) > 1 {
		return false
	}
	return true
}

func shellCommandFor(shell, windows, posix string) string {
	if strings.Contains(strings.ToLower(shell), "power") || strings.HasSuffix(strings.ToLower(shell), "cmd.exe") {
		return windows
	}
	return posix
}

func hasAll(value, left, right string) bool {
	if strings.TrimSpace(left) != "" && !strings.Contains(value, normalize(left)) {
		return false
	}
	if strings.TrimSpace(right) != "" && !strings.Contains(value, normalize(right)) {
		return false
	}
	return true
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer("-", " ", "_", " ", "\"", "", "'", "", "`", "")
	return strings.Join(strings.Fields(replacer.Replace(value)), " ")
}

func looksLikeCommandText(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if strings.ContainsAny(value, "|><;&") {
		return true
	}
	tokens := strings.Fields(value)
	if len(tokens) == 0 {
		return false
	}
	if len(tokens) == 1 {
		return looksLikePath(tokens[0])
	}
	second := tokens[1]
	if strings.HasPrefix(second, "-") || looksLikePath(second) {
		return true
	}
	first := strings.ToLower(tokens[0])
	if common, ok := commonSubcommands()[first]; ok {
		if _, ok := common[strings.ToLower(second)]; ok {
			return true
		}
	}
	return false
}

func commonSubcommands() map[string]map[string]struct{} {
	return map[string]map[string]struct{}{
		"git": {
			"status": {}, "diff": {}, "log": {}, "branch": {}, "checkout": {}, "switch": {}, "merge": {}, "rebase": {}, "pull": {}, "push": {},
		},
		"docker": {
			"ps": {}, "info": {}, "logs": {}, "compose": {}, "build": {}, "run": {}, "exec": {}, "images": {},
		},
		"go": {
			"test": {}, "build": {}, "run": {}, "fmt": {}, "mod": {}, "work": {},
		},
		"npm": {
			"install": {}, "run": {}, "test": {}, "start": {}, "ci": {},
		},
		"python": {
			"-m": {}, "-V": {}, "--version": {},
		},
	}
}

func normalizeRisk(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func normalizeConfidence(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func statusFromExecution(result platform.ExecutionResult, err error) string {
	switch {
	case err == nil:
		return "success"
	case result.TimedOut:
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	default:
		return "failed"
	}
}

func normalizeWorkingDirectory(value string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		if absolute, err := filepath.Abs(value); err == nil {
			return absolute
		}
		return value
	}
	if cwd, err := os.Getwd(); err == nil {
		return cwd
	}
	return ""
}

func looksLikePath(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, ".\\") ||
		strings.HasPrefix(value, "./") ||
		strings.HasPrefix(value, "..\\") ||
		strings.HasPrefix(value, "../") ||
		strings.Contains(value, "\\") ||
		strings.Contains(value, "/") ||
		strings.Contains(value, ":")
}

func containsTemplatePlaceholder(value string) bool {
	value = strings.TrimSpace(value)
	return strings.Contains(value, "<") && strings.Contains(value, ">")
}

func dedupeSteps(values []Step) []Step {
	items := make([]Step, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value.Command = strings.TrimSpace(value.Command)
		value.Reason = strings.TrimSpace(value.Reason)
		value.Source = strings.TrimSpace(value.Source)
		value.Risk = normalizeRisk(value.Risk)
		if value.Command == "" {
			continue
		}
		key := strings.ToLower(value.Command)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	return items
}

func dedupeStrings(values []string) []string {
	items := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	return items
}

func countRunnableSteps(values []Step) int {
	total := 0
	for _, value := range values {
		if value.Runnable {
			total++
		}
	}
	return total
}

func planTitle(plan Plan) string {
	title := strings.TrimSpace(plan.Goal)
	if title == "" {
		title = strings.TrimSpace(plan.Summary)
	}
	if title == "" {
		return "NeoAssist agent session"
	}
	if len(title) <= 80 {
		return title
	}
	return strings.TrimSpace(title[:77]) + "..."
}

func planStepsPayload(steps []Step) []map[string]any {
	items := make([]map[string]any, 0, len(steps))
	for index, step := range steps {
		items = append(items, map[string]any{
			"index":    index + 1,
			"command":  step.Command,
			"reason":   step.Reason,
			"source":   step.Source,
			"risk":     step.Risk,
			"runnable": step.Runnable,
		})
	}
	return items
}

func suggestionToolResults(items []suggestapp.Suggestion) []string {
	results := make([]string, 0, len(items))
	for index, item := range items {
		if index >= 5 {
			break
		}
		results = append(results, fmt.Sprintf("[%s] %s - %s", item.Type, item.Command, firstNonEmpty(item.Reason, item.Detail)))
	}
	if len(results) == 0 {
		return []string{"No matching aliases, snippets, or history commands were found."}
	}
	return results
}

func planToolResults(plan Plan) []string {
	results := make([]string, 0, len(plan.Steps)+1)
	results = append(results, fmt.Sprintf("mode=%s shell=%s cwd=%s ai=%v", plan.Mode, plan.Shell, plan.CWD, plan.UsedAI))
	for index, step := range plan.Steps {
		results = append(results, fmt.Sprintf("%d. %s [%s/%s] %s", index+1, step.Command, step.Source, step.Risk, step.Reason))
	}
	return results
}

func riskToolResults(plan Plan) []string {
	results := make([]string, 0, len(plan.Steps))
	for index, step := range plan.Steps {
		assessment := AssessCommand(step.Command, DefaultApprovalPolicy())
		results = append(results, fmt.Sprintf("%d. %s -> risk=%s category=%s approval_required=%v", index+1, step.Command, assessment.Risk, assessment.Category, assessment.RequiresApproval))
	}
	if len(results) == 0 {
		return []string{"No planned commands were available for risk assessment."}
	}
	return results
}

func compactToolResults(values []string) []string {
	items := dedupeStrings(values)
	if len(items) > 8 {
		return items[:8]
	}
	return items
}

func stepRank(value Step) int {
	score := 0
	switch value.Source {
	case "alias":
		score -= 20
	case "snippet":
		score -= 15
	case "history":
		score -= 10
	case "ai":
		score -= 5
	}
	switch value.Risk {
	case "low":
		score -= 3
	case "medium":
		score += 1
	case "high":
		score += 5
	}
	return score
}

func firstToken(value string) string {
	tokens := strings.Fields(strings.TrimSpace(value))
	if len(tokens) == 0 {
		return ""
	}
	return tokens[0]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func similarityScore(left, right string) int {
	left = normalize(left)
	right = normalize(right)
	if left == "" || right == "" {
		return 0
	}
	switch {
	case left == right:
		return 100
	case strings.HasPrefix(right, left), strings.HasPrefix(left, right):
		return 92
	case strings.Contains(right, left), strings.Contains(left, right):
		return 80
	}
	distance := levenshtein(left, right)
	switch {
	case distance == 1:
		return 90
	case distance == 2:
		return 82
	case distance == 3 && len(left) >= 5:
		return 72
	default:
		return 0
	}
}

func levenshtein(left, right string) int {
	if left == right {
		return 0
	}
	if len(left) == 0 {
		return len(right)
	}
	if len(right) == 0 {
		return len(left)
	}

	previous := make([]int, len(right)+1)
	for index := range previous {
		previous[index] = index
	}

	for i := 1; i <= len(left); i++ {
		current := make([]int, len(right)+1)
		current[0] = i
		for j := 1; j <= len(right); j++ {
			cost := 0
			if left[i-1] != right[j-1] {
				cost = 1
			}
			current[j] = min3(current[j-1]+1, previous[j]+1, previous[j-1]+cost)
		}
		previous = current
	}
	return previous[len(right)]
}

func min3(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}
