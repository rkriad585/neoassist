package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	agentapp "neoassist/internal/app/agent"
	"neoassist/internal/bootstrap"
)

func newAgentCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "agent",
		Short: "Plan, run, and repair terminal tasks with captured execution history",
		Long: stringsTrim(`
NeoAssist agent turns natural-language terminal goals into validated command plans,
executes selected steps with live output, stores the run details, and can build repair
commands from captured failures.
`),
	}

	var (
		planAI  bool
		planCWD string
		force   bool
	)
	planCmd := &cobra.Command{
		Use:   "plan <goal-or-command>",
		Short: "Build a validated command plan for a terminal task",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent plan "check docker daemon"
  neoassist agent plan "git status" --command
  neoassist agent plan "deploy the web stack" --ai`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := agentPlanContext(app, planAI)
			defer cancel()

			plan, err := app.AgentService.Plan(ctx, stringsTrimArgs(args), agentapp.PlanOptions{
				WorkingDirectory: planCWD,
				AllowAI:          planAI,
				ForceCommand:     force,
			})
			if err != nil {
				return err
			}

			renderAgentPlan(app, cmd, "Agent plan", plan)
			return nil
		},
	}
	planCmd.Flags().BoolVar(&planAI, "ai", false, "Ask the configured AI provider for a structured plan and validate it locally")
	planCmd.Flags().StringVar(&planCWD, "cwd", "", "Working directory to use when validating the plan")
	planCmd.Flags().BoolVar(&force, "command", false, "Treat the input as a direct command instead of a goal")

	var (
		startAI        bool
		startCWD       string
		startCommand   bool
		startSessionID int64
	)
	startCmd := &cobra.Command{
		Use:   "start <goal-or-command>",
		Short: "Create a persistent agent session and store its initial plan",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent start "fix failing tests"
  neoassist agent start "git status -sb" --command
  neoassist agent start "deploy the local stack" --ai`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := agentPlanContext(app, startAI)
			defer cancel()
			session, plan, err := app.AgentService.Start(ctx, stringsTrimArgs(args), agentapp.PlanOptions{
				SessionID:        startSessionID,
				WorkingDirectory: startCWD,
				AllowAI:          startAI,
				ForceCommand:     startCommand,
			})
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Agent session %d is ready.", session.ID)))
			renderAgentPlan(app, cmd, "Agent session plan", plan)
			return nil
		},
	}
	startCmd.Flags().BoolVar(&startAI, "ai", false, "Ask the configured AI provider for a structured plan and validate it locally")
	startCmd.Flags().StringVar(&startCWD, "cwd", "", "Working directory to use for planning")
	startCmd.Flags().BoolVar(&startCommand, "command", false, "Treat the input as a direct command instead of a goal")
	startCmd.Flags().Int64Var(&startSessionID, "session", 0, "Attach the plan to an existing session")

	var (
		runAI           bool
		runCWD          string
		runForceCommand bool
		runSessionID    int64
		runStep         int
		runAll          bool
		runTimeout      time.Duration
		runDry          bool
		continueOnError bool
		runApproval     approvalFlags
	)
	runCmd := &cobra.Command{
		Use:   "run <goal-or-command>",
		Short: "Plan and execute a terminal task",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent run "check docker daemon"
  neoassist agent run "git status" --command
  neoassist agent run "fix merge conflicts" --all --ai`,
		RunE: func(cmd *cobra.Command, args []string) error {
			planCtx, planCancel := agentPlanContext(app, runAI)
			defer planCancel()

			session, plan, err := app.AgentService.Start(planCtx, stringsTrimArgs(args), agentapp.PlanOptions{
				SessionID:        runSessionID,
				WorkingDirectory: runCWD,
				AllowAI:          runAI,
				ForceCommand:     runForceCommand,
			})
			if err != nil {
				return err
			}

			renderAgentPlan(app, cmd, "Agent plan", plan)
			if runDry {
				return nil
			}

			execCtx, execCancel := timedContext(runTimeout)
			defer execCancel()
			result, err := app.AgentService.ExecutePlan(execCtx, plan, agentapp.RunSelection{
				SessionID:        session.ID,
				StepIndex:        runStep,
				RunAll:           runAll,
				ContinueOnError:  continueOnError,
				WorkingDirectory: runCWD,
				Approval:         approvalPolicyFor(app, runApproval),
				Approver:         approvalHandlerFor(app, cmd, runApproval),
				Stdout:           cmd.OutOrStdout(),
				Stderr:           cmd.ErrOrStderr(),
			})
			if err != nil {
				if errors.Is(err, agentapp.ErrPlanRequiresSelection) {
					fmt.Fprintln(cmd.ErrOrStderr(), app.Renderer.Warning("The plan has multiple steps. Re-run with `--step <n>` or `--all` to execute it."))
				}
				if len(result.Steps) > 0 {
					renderExecutedSteps(app, cmd, result)
				}
				return err
			}

			renderExecutedSteps(app, cmd, result)
			return nil
		},
	}
	runCmd.Flags().BoolVar(&runAI, "ai", false, "Ask the configured AI provider for a structured plan and validate it locally")
	runCmd.Flags().StringVar(&runCWD, "cwd", "", "Working directory to use for planning and execution")
	runCmd.Flags().BoolVar(&runForceCommand, "command", false, "Treat the input as a direct command instead of a goal")
	runCmd.Flags().Int64Var(&runSessionID, "session", 0, "Attach execution to an existing session")
	runCmd.Flags().IntVar(&runStep, "step", 0, "Run only a specific numbered step from the generated plan")
	runCmd.Flags().BoolVar(&runAll, "all", false, "Run all runnable steps in order")
	runCmd.Flags().BoolVar(&runDry, "dry-run", false, "Show the generated plan without executing it")
	runCmd.Flags().BoolVar(&continueOnError, "continue-on-error", false, "Keep running remaining steps after a failure when using --all")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "Abort execution if the selected command or commands run longer than this duration")
	bindApprovalFlags(runCmd, &runApproval, app.Config.Agent.ApprovalMode)

	var (
		execCWD       string
		execSessionID int64
		execTimeout   time.Duration
		execApproval  approvalFlags
	)
	execCmd := &cobra.Command{
		Use:   "exec <command>",
		Short: "Execute a direct shell command with captured output and agent history",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent exec "git status -sb"
  neoassist agent exec "docker info" --timeout 30s`,
		RunE: func(cmd *cobra.Command, args []string) error {
			session, plan, err := app.AgentService.Start(context.Background(), stringsTrimArgs(args), agentapp.PlanOptions{
				SessionID:        execSessionID,
				WorkingDirectory: execCWD,
				ForceCommand:     true,
			})
			if err != nil {
				return err
			}

			renderAgentPlan(app, cmd, "Direct command", plan)
			execCtx, execCancel := timedContext(execTimeout)
			defer execCancel()

			result, err := app.AgentService.ExecutePlan(execCtx, plan, agentapp.RunSelection{
				SessionID:        session.ID,
				WorkingDirectory: execCWD,
				Approval:         approvalPolicyFor(app, execApproval),
				Approver:         approvalHandlerFor(app, cmd, execApproval),
				Stdout:           cmd.OutOrStdout(),
				Stderr:           cmd.ErrOrStderr(),
			})
			renderExecutedSteps(app, cmd, result)
			return err
		},
	}
	execCmd.Flags().StringVar(&execCWD, "cwd", "", "Working directory to use for execution")
	execCmd.Flags().Int64Var(&execSessionID, "session", 0, "Attach execution to an existing session")
	execCmd.Flags().DurationVar(&execTimeout, "timeout", 0, "Abort execution if the command runs longer than this duration")
	bindApprovalFlags(execCmd, &execApproval, app.Config.Agent.ApprovalMode)

	var (
		fixAI            bool
		fixRun           bool
		fixStep          int
		fixAll           bool
		fixTimeout       time.Duration
		fixContinueError bool
		fixApproval      approvalFlags
	)
	fixCmd := &cobra.Command{
		Use:   "fix [run-id]",
		Short: "Diagnose the most recent failed agent run and suggest repair commands",
		Args:  cobra.MaximumNArgs(1),
		Example: `  neoassist agent fix
  neoassist agent fix 12 --ai
  neoassist agent fix 12 --run --step 1`,
		RunE: func(cmd *cobra.Command, args []string) error {
			runID := int64(0)
			if len(args) == 1 {
				parsed, err := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
				if err != nil {
					return fmt.Errorf("parse run id: %w", err)
				}
				runID = parsed
			}

			ctx, cancel := agentPlanContext(app, fixAI)
			defer cancel()
			repair, err := app.AgentService.Fix(ctx, runID, fixAI)
			if err != nil {
				return err
			}

			renderAgentRepair(app, cmd, repair)
			if !fixRun {
				return nil
			}

			execCtx, execCancel := timedContext(fixTimeout)
			defer execCancel()
			plan := agentapp.Plan{
				SessionID:  repair.Run.SessionID,
				Mode:       "repair",
				Goal:       repair.Run.Goal,
				Shell:      repair.Run.Shell,
				CWD:        repair.Run.CWD,
				Summary:    repair.Summary,
				Confidence: "medium",
				Warnings:   repair.Warnings,
				Steps:      repair.Steps,
			}
			result, err := app.AgentService.ExecutePlan(execCtx, plan, agentapp.RunSelection{
				SessionID:        repair.Run.SessionID,
				StepIndex:        fixStep,
				RunAll:           fixAll,
				ContinueOnError:  fixContinueError,
				WorkingDirectory: repair.Run.CWD,
				Approval:         approvalPolicyFor(app, fixApproval),
				Approver:         approvalHandlerFor(app, cmd, fixApproval),
				Stdout:           cmd.OutOrStdout(),
				Stderr:           cmd.ErrOrStderr(),
			})
			renderExecutedSteps(app, cmd, result)
			return err
		},
	}
	fixCmd.Flags().BoolVar(&fixAI, "ai", false, "Ask the configured AI provider for repair steps and validate them locally")
	fixCmd.Flags().BoolVar(&fixRun, "run", false, "Execute the selected repair step or steps after printing the repair plan")
	fixCmd.Flags().IntVar(&fixStep, "step", 0, "Run only a specific numbered repair step")
	fixCmd.Flags().BoolVar(&fixAll, "all", false, "Run all runnable repair steps in order")
	fixCmd.Flags().BoolVar(&fixContinueError, "continue-on-error", false, "Keep running remaining repair steps after a failure when using --all")
	fixCmd.Flags().DurationVar(&fixTimeout, "timeout", 0, "Abort repair execution if the selected command or commands run longer than this duration")
	bindApprovalFlags(fixCmd, &fixApproval, app.Config.Agent.ApprovalMode)

	var (
		rerunSessionID int64
		rerunNew       bool
		rerunTimeout   time.Duration
		rerunApproval  approvalFlags
	)
	rerunCmd := &cobra.Command{
		Use:   "rerun <run-id>",
		Short: "Replay a recorded agent command run",
		Args:  cobra.ExactArgs(1),
		Example: `  neoassist agent rerun 4
  neoassist agent rerun 4 --new-session
  neoassist agent rerun 4 --session 2`,
		RunE: func(cmd *cobra.Command, args []string) error {
			runID, err := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
			if err != nil {
				return fmt.Errorf("parse run id: %w", err)
			}
			run, err := app.AgentService.GetRun(context.Background(), runID)
			if err != nil {
				return err
			}
			sessionID := run.SessionID
			if rerunSessionID > 0 {
				sessionID = rerunSessionID
			}
			if rerunNew {
				sessionID = 0
			}

			session, plan, err := app.AgentService.Start(context.Background(), run.Command, agentapp.PlanOptions{
				SessionID:        sessionID,
				WorkingDirectory: run.CWD,
				ForceCommand:     true,
			})
			if err != nil {
				return err
			}
			renderAgentPlan(app, cmd, "Replay plan", plan)
			execCtx, execCancel := timedContext(rerunTimeout)
			defer execCancel()
			result, err := app.AgentService.ExecutePlan(execCtx, plan, agentapp.RunSelection{
				SessionID:        session.ID,
				WorkingDirectory: run.CWD,
				Approval:         approvalPolicyFor(app, rerunApproval),
				Approver:         approvalHandlerFor(app, cmd, rerunApproval),
				Stdout:           cmd.OutOrStdout(),
				Stderr:           cmd.ErrOrStderr(),
			})
			renderExecutedSteps(app, cmd, result)
			return err
		},
	}
	rerunCmd.Flags().Int64Var(&rerunSessionID, "session", 0, "Attach replay to a specific session")
	rerunCmd.Flags().BoolVar(&rerunNew, "new-session", false, "Replay the command in a new session")
	rerunCmd.Flags().DurationVar(&rerunTimeout, "timeout", 0, "Abort replay execution if the command runs longer than this duration")
	bindApprovalFlags(rerunCmd, &rerunApproval, app.Config.Agent.ApprovalMode)

	var (
		loopAI           bool
		loopCWD          string
		loopForceCommand bool
		loopSessionID    int64
		loopIterations   int
		loopTimeout      time.Duration
		loopDry          bool
		loopAutoRepair   bool
		loopApproval     approvalFlags
	)
	loopCmd := &cobra.Command{
		Use:   "loop <goal-or-command>",
		Short: "Run an observe-plan-execute-repair agent loop",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent loop "check docker daemon"
  neoassist agent loop "go test ./..." --command --auto-repair
  neoassist agent loop "fix failing tests" --ai --approval safe-auto`,
		RunE: func(cmd *cobra.Command, args []string) error {
			planCtx, planCancel := agentPlanContext(app, loopAI)
			defer planCancel()
			execCtx, execCancel := timedContext(loopTimeout)
			defer execCancel()
			return runAgentLoopCLI(app, cmd, planCtx, execCtx, stringsTrimArgs(args), agentLoopCLIOptions{
				SessionID:        loopSessionID,
				WorkingDirectory: loopCWD,
				AllowAI:          loopAI,
				ForceCommand:     loopForceCommand,
				MaxIterations:    loopIterations,
				AutoRepair:       loopAutoRepair,
				DryRun:           loopDry,
				Approval:         loopApproval,
			})
		},
	}
	loopCmd.Flags().BoolVar(&loopAI, "ai", false, "Ask the configured AI provider for plans and repair steps")
	loopCmd.Flags().StringVar(&loopCWD, "cwd", "", "Working directory to use for planning and execution")
	loopCmd.Flags().BoolVar(&loopForceCommand, "command", false, "Treat the input as a direct command instead of a goal")
	loopCmd.Flags().Int64Var(&loopSessionID, "session", 0, "Attach the loop to an existing session")
	loopCmd.Flags().IntVar(&loopIterations, "max-iterations", app.Config.Agent.MaxIterations, "Maximum observe/repair iterations")
	loopCmd.Flags().BoolVar(&loopDry, "dry-run", false, "Show the first generated plan without executing it")
	loopCmd.Flags().BoolVar(&loopAutoRepair, "auto-repair", true, "Generate and run repair steps after a failed command")
	loopCmd.Flags().DurationVar(&loopTimeout, "timeout", configuredAgentTimeout(app), "Abort execution if a command runs longer than this duration")
	bindApprovalFlags(loopCmd, &loopApproval, app.Config.Agent.ApprovalMode)

	toolsCmd := &cobra.Command{
		Use:   "tools",
		Short: "List internal tools available to agent loops",
		RunE: func(cmd *cobra.Command, args []string) error {
			renderAgentTools(app, cmd)
			return nil
		},
	}

	var (
		toolLoopAI         bool
		toolLoopCWD        string
		toolLoopCommand    bool
		toolLoopSessionID  int64
		toolLoopMaxCalls   int
		toolLoopRun        bool
		toolLoopRunAll     bool
		toolLoopStep       int
		toolLoopTimeout    time.Duration
		toolLoopApproval   approvalFlags
		toolLoopContinueOn bool
	)
	toolLoopCmd := &cobra.Command{
		Use:   "tool-loop <goal-or-command>",
		Short: "Run the internal tool loop and produce a validated agent plan",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent tool-loop "check docker daemon"
  neoassist agent tool-loop "fix failing tests" --ai
  neoassist agent tool-loop "go test ./..." --command --run`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := agentPlanContext(app, toolLoopAI)
			defer cancel()
			report, err := app.AgentService.ToolLoop(ctx, stringsTrimArgs(args), agentapp.ToolLoopOptions{
				SessionID:        toolLoopSessionID,
				WorkingDirectory: toolLoopCWD,
				AllowAI:          toolLoopAI,
				ForceCommand:     toolLoopCommand,
				MaxToolCalls:     toolLoopMaxCalls,
			})
			if err != nil {
				return err
			}
			renderToolLoopReport(app, cmd, report)
			if !toolLoopRun {
				return nil
			}
			execCtx, execCancel := timedContext(toolLoopTimeout)
			defer execCancel()
			result, err := app.AgentService.ExecutePlan(execCtx, report.Plan, agentapp.RunSelection{
				SessionID:        report.SessionID,
				StepIndex:        toolLoopStep,
				RunAll:           toolLoopRunAll,
				ContinueOnError:  toolLoopContinueOn,
				WorkingDirectory: toolLoopCWD,
				Approval:         approvalPolicyFor(app, toolLoopApproval),
				Approver:         approvalHandlerFor(app, cmd, toolLoopApproval),
				Stdout:           cmd.OutOrStdout(),
				Stderr:           cmd.ErrOrStderr(),
			})
			if err != nil {
				if errors.Is(err, agentapp.ErrPlanRequiresSelection) {
					fmt.Fprintln(cmd.ErrOrStderr(), app.Renderer.Warning("The plan has multiple steps. Re-run with `--step <n>` or `--all` to execute it."))
				}
				if len(result.Steps) > 0 {
					renderExecutedSteps(app, cmd, result)
				}
				return err
			}
			renderExecutedSteps(app, cmd, result)
			return nil
		},
	}
	toolLoopCmd.Flags().BoolVar(&toolLoopAI, "ai", false, "Ask the configured AI provider during plan construction")
	toolLoopCmd.Flags().StringVar(&toolLoopCWD, "cwd", "", "Working directory to use for tool calls and planning")
	toolLoopCmd.Flags().BoolVar(&toolLoopCommand, "command", false, "Treat the input as a direct command instead of a goal")
	toolLoopCmd.Flags().Int64Var(&toolLoopSessionID, "session", 0, "Attach tool-loop events to an existing session")
	toolLoopCmd.Flags().IntVar(&toolLoopMaxCalls, "max-tool-calls", 6, "Maximum internal tool-call summaries to show and record")
	toolLoopCmd.Flags().BoolVar(&toolLoopRun, "run", false, "Execute the generated plan after printing tool-loop results")
	toolLoopCmd.Flags().IntVar(&toolLoopStep, "step", 0, "Run only a specific numbered step when using --run")
	toolLoopCmd.Flags().BoolVar(&toolLoopRunAll, "all", false, "Run all runnable steps when using --run")
	toolLoopCmd.Flags().BoolVar(&toolLoopContinueOn, "continue-on-error", false, "Keep running remaining steps after a failure when using --run --all")
	toolLoopCmd.Flags().DurationVar(&toolLoopTimeout, "timeout", configuredAgentTimeout(app), "Abort execution if selected commands run longer than this duration")
	bindApprovalFlags(toolLoopCmd, &toolLoopApproval, app.Config.Agent.ApprovalMode)

	var inspectApproval approvalFlags
	inspectCmd := &cobra.Command{
		Use:   "inspect <command>",
		Short: "Classify command risk and approval requirements",
		Args:  cobra.MinimumNArgs(1),
		Example: `  neoassist agent inspect "git status -sb"
  neoassist agent inspect "git reset --hard" --approval safe-auto`,
		RunE: func(cmd *cobra.Command, args []string) error {
			assessment := agentapp.AssessCommand(stringsTrimArgs(args), approvalPolicyFor(app, inspectApproval))
			renderCommandAssessment(app, cmd, assessment)
			return nil
		},
	}
	bindApprovalFlags(inspectCmd, &inspectApproval, app.Config.Agent.ApprovalMode)

	var historyLimit int
	historyCmd := &cobra.Command{
		Use:   "history",
		Short: "List recent agent runs",
		RunE: func(cmd *cobra.Command, args []string) error {
			runs, err := app.AgentService.ListRuns(context.Background(), historyLimit)
			if err != nil {
				return err
			}
			if len(runs) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No agent runs have been recorded yet."))
				return nil
			}

			rows := make([][]string, 0, len(runs))
			for _, run := range runs {
				rows = append(rows, []string{
					fmt.Sprintf("%d", run.ID),
					fmt.Sprintf("%d", run.SessionID),
					run.Status,
					run.Source,
					run.Command,
					run.Duration.Round(time.Millisecond).String(),
					run.CreatedAt.Local().Format(time.RFC3339),
				})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Agent runs"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Session", "Status", "Source", "Command", "Duration", "Started"}, rows))
			return nil
		},
	}
	historyCmd.Flags().IntVar(&historyLimit, "limit", 12, "Maximum number of agent runs to show")

	showCmd := &cobra.Command{
		Use:   "show <run-id>",
		Short: "Show the details and captured output for a recorded agent run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			runID, err := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
			if err != nil {
				return fmt.Errorf("parse run id: %w", err)
			}
			run, err := app.AgentService.GetRun(context.Background(), runID)
			if err != nil {
				return err
			}

			body := app.Renderer.KeyValue([][2]string{
				{"ID", fmt.Sprintf("%d", run.ID)},
				{"Session", fmt.Sprintf("%d", run.SessionID)},
				{"Status", run.Status},
				{"Source", run.Source},
				{"Shell", run.Shell},
				{"CWD", run.CWD},
				{"Command", run.Command},
				{"Exit code", fmt.Sprintf("%d", run.ExitCode)},
				{"Duration", run.Duration.Round(time.Millisecond).String()},
				{"Started", run.CreatedAt.Local().Format(time.RFC3339)},
				{"Summary", run.Summary},
			})
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Agent run", body))
			if strings.TrimSpace(run.Stdout) != "" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("STDOUT", run.Stdout))
			}
			if strings.TrimSpace(run.Stderr) != "" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("STDERR", run.Stderr))
			}
			return nil
		},
	}

	command.AddCommand(planCmd, startCmd, runCmd, execCmd, fixCmd, rerunCmd, loopCmd, toolsCmd, toolLoopCmd, inspectCmd, historyCmd, showCmd)
	return command
}

func renderAgentPlan(app *bootstrap.App, cmd *cobra.Command, title string, plan agentapp.Plan) {
	kvRows := [][2]string{
		{"Mode", plan.Mode},
		{"Shell", plan.Shell},
		{"CWD", plan.CWD},
		{"Confidence", plan.Confidence},
		{"AI", fmt.Sprintf("%v", plan.UsedAI)},
	}
	if plan.SessionID > 0 {
		kvRows = append([][2]string{{"Session", fmt.Sprintf("%d", plan.SessionID)}}, kvRows...)
	}
	header := app.Renderer.KeyValue(kvRows)
	body := header + "\n\n" + plan.Summary
	if len(plan.Warnings) > 0 {
		body += "\n\nWarnings\n" + app.Renderer.Bullets(plan.Warnings)
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card(title, body))

	rows := make([][]string, 0, len(plan.Steps))
	for index, step := range plan.Steps {
		rows = append(rows, []string{
			fmt.Sprintf("%d", index+1),
			step.Source,
			step.Risk,
			fmt.Sprintf("%v", step.Runnable),
			step.Command,
			step.Reason,
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Planned steps"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Step", "Source", "Risk", "Runnable", "Command", "Reason"}, rows))
}

func renderExecutedSteps(app *bootstrap.App, cmd *cobra.Command, result agentapp.RunResult) {
	if len(result.Steps) == 0 {
		return
	}
	rows := make([][]string, 0, len(result.Steps))
	for _, step := range result.Steps {
		rows = append(rows, []string{
			fmt.Sprintf("%d", step.Record.ID),
			fmt.Sprintf("%d", step.Record.SessionID),
			step.Record.Status,
			fmt.Sprintf("%d", step.Record.ExitCode),
			step.Record.Duration.Round(time.Millisecond).String(),
			step.Step.Command,
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Executed steps"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Run ID", "Session", "Status", "Exit", "Duration", "Command"}, rows))
}

func renderAgentRepair(app *bootstrap.App, cmd *cobra.Command, repair agentapp.RepairPlan) {
	body := app.Renderer.KeyValue([][2]string{
		{"Run ID", fmt.Sprintf("%d", repair.Run.ID)},
		{"Session", fmt.Sprintf("%d", repair.Run.SessionID)},
		{"Status", repair.Run.Status},
		{"Command", repair.Run.Command},
		{"Exit code", fmt.Sprintf("%d", repair.Run.ExitCode)},
	}) + "\n\n" + repair.Summary
	if len(repair.Causes) > 0 {
		body += "\n\nLikely causes\n" + app.Renderer.Bullets(repair.Causes)
	}
	if len(repair.Warnings) > 0 {
		body += "\n\nWarnings\n" + app.Renderer.Bullets(repair.Warnings)
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Repair plan", body))

	rows := make([][]string, 0, len(repair.Steps))
	for index, step := range repair.Steps {
		rows = append(rows, []string{
			fmt.Sprintf("%d", index+1),
			step.Source,
			step.Risk,
			fmt.Sprintf("%v", step.Runnable),
			step.Command,
			step.Reason,
		})
	}
	if len(rows) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Repair steps"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Step", "Source", "Risk", "Runnable", "Command", "Reason"}, rows))
	}
}

func agentPlanContext(app *bootstrap.App, useAI bool) (context.Context, context.CancelFunc) {
	if useAI {
		return aiContextFor(app)
	}
	return context.WithCancel(context.Background())
}

type approvalFlags struct {
	mode  string
	allow []string
	deny  []string
	yes   bool
}

func bindApprovalFlags(cmd *cobra.Command, flags *approvalFlags, defaultMode string) {
	flags.mode = agentapp.NormalizeApprovalMode(defaultMode)
	cmd.Flags().StringVar(&flags.mode, "approval", flags.mode, "Approval mode: manual, safe-auto, or full-auto")
	cmd.Flags().StringSliceVar(&flags.allow, "allow", nil, "Command pattern to auto-approve; repeat or comma-separate")
	cmd.Flags().StringSliceVar(&flags.deny, "deny", nil, "Command pattern to block; repeat or comma-separate")
	cmd.Flags().BoolVarP(&flags.yes, "yes", "y", false, "Approve required prompts for this invocation")
}

func approvalPolicyFor(app *bootstrap.App, flags approvalFlags) agentapp.ApprovalPolicy {
	mode := agentapp.NormalizeApprovalMode(flags.mode)
	if flags.yes {
		mode = agentapp.ApprovalFullAuto
	}
	return agentapp.NormalizeApprovalPolicy(agentapp.ApprovalPolicy{
		Mode:          mode,
		AllowPatterns: append(append([]string{}, app.Config.Agent.AllowPatterns...), flags.allow...),
		DenyPatterns:  append(append([]string{}, app.Config.Agent.DenyPatterns...), flags.deny...),
	})
}

func approvalHandlerFor(app *bootstrap.App, cmd *cobra.Command, flags approvalFlags) agentapp.Approver {
	policy := approvalPolicyFor(app, flags)
	if policy.Mode == agentapp.ApprovalFullAuto {
		return nil
	}
	scanner := bufio.NewScanner(cmd.InOrStdin())
	return func(ctx context.Context, request agentapp.ApprovalRequest) (agentapp.ApprovalDecision, error) {
		_ = ctx
		renderCommandAssessment(app, cmd, request.Assessment)
		fmt.Fprintf(cmd.OutOrStdout(), "Approve step %d? Type yes to run: ", request.StepIndex)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return agentapp.ApprovalDecision{}, fmt.Errorf("read approval: %w", err)
			}
			return agentapp.ApprovalDecision{Approved: false, Reason: "No approval input was provided."}, nil
		}
		answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
		switch answer {
		case "y", "yes", "approve", "run":
			return agentapp.ApprovalDecision{Approved: true, Reason: "Approved by operator."}, nil
		default:
			return agentapp.ApprovalDecision{Approved: false, Reason: "Denied by operator."}, nil
		}
	}
}

func renderCommandAssessment(app *bootstrap.App, cmd *cobra.Command, assessment agentapp.CommandAssessment) {
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Command assessment", app.Renderer.KeyValue([][2]string{
		{"Command", assessment.Command},
		{"Risk", assessment.Risk},
		{"Category", assessment.Category},
		{"Approval mode", assessment.ApprovalMode},
		{"Requires approval", fmt.Sprintf("%v", assessment.RequiresApproval)},
		{"Allowed by policy", fmt.Sprintf("%v", assessment.Allowed)},
		{"Denied by policy", fmt.Sprintf("%v", assessment.Denied)},
		{"Matched pattern", assessment.MatchedPattern},
		{"Mutates workspace", fmt.Sprintf("%v", assessment.MutatesWorkspace)},
		{"Uses network", fmt.Sprintf("%v", assessment.UsesNetwork)},
		{"Destructive", fmt.Sprintf("%v", assessment.Destructive)},
	})))
	if len(assessment.Reasons) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Reasons"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(assessment.Reasons))
	}
}

func renderAgentTools(app *bootstrap.App, cmd *cobra.Command) {
	items := agentapp.ToolCatalog()
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			item.Name,
			fmt.Sprintf("%v", item.Mutates),
			item.Description,
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Agent tools"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Tool", "Mutates", "Description"}, rows))
}

func renderToolLoopReport(app *bootstrap.App, cmd *cobra.Command, report agentapp.ToolLoopReport) {
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Tool loop", app.Renderer.KeyValue([][2]string{
		{"Session", fmt.Sprintf("%d", report.SessionID)},
		{"Goal", report.Goal},
		{"AI", fmt.Sprintf("%v", report.UsedAI)},
		{"Calls", fmt.Sprintf("%d", len(report.Calls))},
		{"Summary", report.Summary},
	})))
	if len(report.Warnings) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Tool loop warnings"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(report.Warnings))
	}
	if len(report.Calls) > 0 {
		rows := make([][]string, 0, len(report.Calls))
		for _, call := range report.Calls {
			rows = append(rows, []string{
				call.Name,
				call.Duration.Round(time.Millisecond).String(),
				call.Summary,
				strings.Join(call.Results, "\n"),
			})
		}
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Tool calls"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Tool", "Duration", "Summary", "Results"}, rows))
	}
	renderAgentPlan(app, cmd, "Tool loop plan", report.Plan)
}

type agentLoopCLIOptions struct {
	SessionID        int64
	WorkingDirectory string
	AllowAI          bool
	ForceCommand     bool
	MaxIterations    int
	AutoRepair       bool
	DryRun           bool
	Approval         approvalFlags
}

func runAgentLoopCLI(app *bootstrap.App, cmd *cobra.Command, planCtx context.Context, execCtx context.Context, goal string, options agentLoopCLIOptions) error {
	maxIterations := options.MaxIterations
	if maxIterations <= 0 {
		maxIterations = 3
	}
	session, plan, err := app.AgentService.Start(planCtx, goal, agentapp.PlanOptions{
		SessionID:        options.SessionID,
		WorkingDirectory: options.WorkingDirectory,
		AllowAI:          options.AllowAI,
		ForceCommand:     options.ForceCommand,
	})
	if err != nil {
		return err
	}
	renderAgentPlan(app, cmd, "Agent loop plan", plan)
	if options.DryRun {
		return nil
	}

	activePlan := plan
	for iteration := 1; iteration <= maxIterations; iteration++ {
		result, runErr := app.AgentService.ExecutePlan(execCtx, activePlan, agentapp.RunSelection{
			SessionID:        session.ID,
			RunAll:           true,
			ContinueOnError:  false,
			WorkingDirectory: firstNonEmpty(options.WorkingDirectory, activePlan.CWD),
			Approval:         approvalPolicyFor(app, options.Approval),
			Approver:         approvalHandlerFor(app, cmd, options.Approval),
			Stdout:           cmd.OutOrStdout(),
			Stderr:           cmd.ErrOrStderr(),
		})
		renderExecutedSteps(app, cmd, result)
		if runErr == nil {
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Agent loop completed after %d iteration(s).", iteration)))
			return nil
		}
		if !options.AutoRepair || iteration == maxIterations {
			return runErr
		}
		failed, ok := lastFailedExecutedStep(result)
		if !ok {
			return runErr
		}
		repair, repairErr := app.AgentService.Fix(planCtx, failed.Record.ID, options.AllowAI)
		if repairErr != nil {
			return repairErr
		}
		renderAgentRepair(app, cmd, repair)
		activePlan = agentapp.Plan{
			SessionID:  session.ID,
			Mode:       "repair",
			Goal:       repair.Run.Goal,
			Shell:      repair.Run.Shell,
			CWD:        repair.Run.CWD,
			Summary:    repair.Summary,
			Confidence: "medium",
			Warnings:   repair.Warnings,
			Steps:      repair.Steps,
			UsedAI:     repair.UsedAI,
		}
	}
	return nil
}

func lastFailedExecutedStep(result agentapp.RunResult) (agentapp.ExecutedStep, bool) {
	for index := len(result.Steps) - 1; index >= 0; index-- {
		step := result.Steps[index]
		if step.Record.Status != "success" {
			return step, true
		}
	}
	return agentapp.ExecutedStep{}, false
}

func configuredAgentTimeout(app *bootstrap.App) time.Duration {
	if app.Config.Agent.CommandTimeoutSeconds <= 0 {
		return 0
	}
	return time.Duration(app.Config.Agent.CommandTimeoutSeconds) * time.Second
}
