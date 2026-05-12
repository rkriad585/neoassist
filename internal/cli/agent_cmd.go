package cli

import (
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

	var (
		execCWD       string
		execSessionID int64
		execTimeout   time.Duration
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

	var (
		fixAI            bool
		fixRun           bool
		fixStep          int
		fixAll           bool
		fixTimeout       time.Duration
		fixContinueError bool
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

	var (
		rerunSessionID int64
		rerunNew       bool
		rerunTimeout   time.Duration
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

	command.AddCommand(planCmd, startCmd, runCmd, execCmd, fixCmd, rerunCmd, historyCmd, showCmd)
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
