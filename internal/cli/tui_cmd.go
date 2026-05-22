package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	agentapp "neoassist/internal/app/agent"
	"neoassist/internal/bootstrap"
)

func newTUICmd(app *bootstrap.App) *cobra.Command {
	var activeSession int64
	command := &cobra.Command{
		Use:   "tui",
		Short: "Open an interactive session console for agent workflows",
		Long: stringsTrim(`
NeoAssist TUI is a keyboard-first session console. It lets you browse sessions,
inspect timelines, execute commands into a session, replay runs, fork sessions,
and trigger repair plans without leaving the terminal.
`),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(app, cmd, activeSession)
		},
	}
	command.Flags().Int64Var(&activeSession, "session", 0, "Open with an existing session selected")
	return command
}

func runTUI(app *bootstrap.App, cmd *cobra.Command, activeSession int64) error {
	out := cmd.OutOrStdout()
	in := cmd.InOrStdin()
	fmt.Fprintln(out, app.Renderer.Card("NeoAssist TUI", app.Renderer.Bullets([]string{
		"Commands: list, open <id>, resume <id>, search <query>, exec <command>, diff [path], review [path], patch-check <path>, patch-apply <path>, fix <run-id>, rerun <run-id>, fork <id>, export <id> <path>, help, quit",
		"Active session: " + formatActiveSession(activeSession),
	})))
	if activeSession > 0 {
		if err := renderSessionByID(app, cmd, activeSession); err != nil {
			return err
		}
	}

	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "\nneoassist> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		name, rest := splitTUICommand(line)
		switch name {
		case "quit", "exit":
			return nil
		case "help", "?":
			renderTUIHelp(app, cmd, activeSession)
		case "list":
			if err := renderSessionList(app, cmd, 12); err != nil {
				return err
			}
		case "open", "show":
			id, err := parseTUIID(rest, "session")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = id
			if err := renderSessionByID(app, cmd, id); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "resume":
			id, err := parseTUIID(rest, "session")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			record, events, err := app.SessionService.Resume(context.Background(), id)
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = record.ID
			renderSession(app, cmd, record)
			renderSessionEvents(app, cmd, events)
		case "search":
			if strings.TrimSpace(rest) == "" {
				fmt.Fprintln(out, app.Renderer.Error("search query is required"))
				continue
			}
			if err := renderSessionSearch(app, cmd, rest, 12); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "fork":
			id, err := parseTUIID(rest, "session")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			record, err := app.SessionService.Fork(context.Background(), id, "")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = record.ID
			renderSession(app, cmd, record)
		case "export":
			id, path, err := parseTUIExport(rest)
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			if err := exportSessionToPath(app, id, path); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			fmt.Fprintln(out, app.Renderer.Success(fmt.Sprintf("Exported session %d to %s.", id, path)))
		case "exec":
			if strings.TrimSpace(rest) == "" {
				fmt.Fprintln(out, app.Renderer.Error("exec command is required"))
				continue
			}
			sessionID, err := executeTUICommand(app, cmd, activeSession, rest)
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = sessionID
		case "diff":
			if err := renderWorkspaceDiff(app, cmd, rest); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "review":
			if err := renderTUIReview(app, cmd, rest); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "patch-check":
			if err := runTUIPatch(app, cmd, rest, true); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "patch-apply":
			if err := runTUIPatch(app, cmd, rest, false); err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
			}
		case "fix":
			id, err := parseTUIID(rest, "run")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			repair, err := app.AgentService.Fix(context.Background(), id, false)
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = repair.Run.SessionID
			renderAgentRepair(app, cmd, repair)
		case "rerun":
			id, err := parseTUIID(rest, "run")
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			sessionID, err := rerunAgentRun(app, cmd, id, activeSession)
			if err != nil {
				fmt.Fprintln(out, app.Renderer.Error(err.Error()))
				continue
			}
			activeSession = sessionID
		default:
			fmt.Fprintln(out, app.Renderer.Error(fmt.Sprintf("unknown TUI command %q", name)))
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read TUI input: %w", err)
	}
	return nil
}

func renderTUIHelp(app *bootstrap.App, cmd *cobra.Command, activeSession int64) {
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("TUI commands", app.Renderer.Bullets([]string{
		"list: show recent sessions",
		"open <id>: select a session and show its timeline",
		"resume <id>: mark a session active and append a resume event",
		"search <query>: search session titles, objectives, and event payloads",
		"exec <command>: run a direct command inside the active session",
		"diff [path]: show a git diff for the workspace or a file",
		"review [path]: review workspace changes for common risks",
		"patch-check <path>: validate a unified diff file",
		"patch-apply <path>: apply a unified diff file",
		"fix <run-id>: build repair steps from a failed run",
		"rerun <run-id>: replay a recorded command",
		"fork <id>: create a new session from an existing objective",
		"export <id> <path>: write a JSON session export",
		"quit: leave the console",
		"Active session: " + formatActiveSession(activeSession),
	})))
}

func renderSessionList(app *bootstrap.App, cmd *cobra.Command, limit int) error {
	items, err := app.SessionService.List(context.Background(), limit)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No agent sessions have been recorded yet."))
		return nil
	}
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			fmt.Sprintf("%d", item.ID),
			item.Status,
			item.Title,
			item.UpdatedAt.Local().Format(time.RFC3339),
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Sessions"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Status", "Title", "Updated"}, rows))
	return nil
}

func renderSessionSearch(app *bootstrap.App, cmd *cobra.Command, query string, limit int) error {
	items, err := app.SessionService.Search(context.Background(), query, limit)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No sessions matched the query."))
		return nil
	}
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			fmt.Sprintf("%d", item.ID),
			item.Status,
			item.Title,
			item.Objective,
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Session matches"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Status", "Title", "Objective"}, rows))
	return nil
}

func renderSessionByID(app *bootstrap.App, cmd *cobra.Command, id int64) error {
	record, err := app.SessionService.Get(context.Background(), id)
	if err != nil {
		return err
	}
	events, err := app.SessionService.Events(context.Background(), id, 50)
	if err != nil {
		return err
	}
	renderSession(app, cmd, record)
	renderSessionEvents(app, cmd, events)
	return nil
}

func executeTUICommand(app *bootstrap.App, cmd *cobra.Command, activeSession int64, commandText string) (int64, error) {
	session, plan, err := app.AgentService.Start(context.Background(), commandText, agentapp.PlanOptions{
		SessionID:    activeSession,
		ForceCommand: true,
	})
	if err != nil {
		return 0, err
	}
	renderAgentPlan(app, cmd, "TUI command plan", plan)
	result, err := app.AgentService.ExecutePlan(context.Background(), plan, agentapp.RunSelection{
		SessionID: session.ID,
		Stdout:    cmd.OutOrStdout(),
		Stderr:    cmd.ErrOrStderr(),
	})
	renderExecutedSteps(app, cmd, result)
	return session.ID, err
}

func rerunAgentRun(app *bootstrap.App, cmd *cobra.Command, runID int64, activeSession int64) (int64, error) {
	run, err := app.AgentService.GetRun(context.Background(), runID)
	if err != nil {
		return 0, err
	}
	sessionID := activeSession
	if sessionID == 0 {
		sessionID = run.SessionID
	}
	session, plan, err := app.AgentService.Start(context.Background(), run.Command, agentapp.PlanOptions{
		SessionID:        sessionID,
		WorkingDirectory: run.CWD,
		ForceCommand:     true,
	})
	if err != nil {
		return 0, err
	}
	renderAgentPlan(app, cmd, "Replay plan", plan)
	result, err := app.AgentService.ExecutePlan(context.Background(), plan, agentapp.RunSelection{
		SessionID:        session.ID,
		WorkingDirectory: run.CWD,
		Stdout:           cmd.OutOrStdout(),
		Stderr:           cmd.ErrOrStderr(),
	})
	renderExecutedSteps(app, cmd, result)
	return session.ID, err
}

func exportSessionToPath(app *bootstrap.App, id int64, path string) error {
	payload, err := app.SessionService.Export(context.Background(), id)
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode session export: %w", err)
	}
	return writeFileAtomic(path, encoded, 0o644)
}

func splitTUICommand(line string) (string, string) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", ""
	}
	name := strings.ToLower(fields[0])
	return name, strings.TrimSpace(strings.TrimPrefix(line, fields[0]))
}

func parseTUIID(raw string, label string) (int64, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return 0, fmt.Errorf("%s id is required", label)
	}
	id, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s id: %w", label, err)
	}
	if id <= 0 {
		return 0, fmt.Errorf("%s id must be positive", label)
	}
	return id, nil
}

func parseTUIExport(raw string) (int64, string, error) {
	fields := strings.Fields(raw)
	if len(fields) < 2 {
		return 0, "", fmt.Errorf("export requires <session-id> <path>")
	}
	id, err := parseTUIID(fields[0], "session")
	if err != nil {
		return 0, "", err
	}
	return id, fields[1], nil
}

func formatActiveSession(id int64) string {
	if id <= 0 {
		return "none"
	}
	return fmt.Sprintf("%d", id)
}

func renderWorkspaceDiff(app *bootstrap.App, cmd *cobra.Command, raw string) error {
	target := strings.TrimSpace(raw)
	diff, err := app.CodeService.Diff(context.Background(), target, false, 3)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Workspace diff", app.Renderer.KeyValue([][2]string{
		{"Root", diff.Root},
		{"Path", firstNonEmpty(diff.Path, "all files")},
		{"Files", fmt.Sprintf("%d", len(diff.Files))},
	})))
	if len(diff.Files) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Changed files"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(diff.Files))
	}
	if diff.Text != "" {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Patch"))
		fmt.Fprintln(cmd.OutOrStdout(), diff.Text)
	}
	if diff.Truncated {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("Diff output was truncated."))
	}
	return nil
}

func runTUIPatch(app *bootstrap.App, cmd *cobra.Command, raw string, checkOnly bool) error {
	path := strings.TrimSpace(raw)
	if path == "" {
		return fmt.Errorf("patch file path is required")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read patch file: %w", err)
	}
	if checkOnly {
		result, err := app.CodeService.CheckPatch(context.Background(), string(contents), false)
		renderPatchResult(app, cmd, result)
		return err
	}
	result, err := app.CodeService.ApplyPatch(context.Background(), string(contents), false)
	renderPatchResult(app, cmd, result)
	return err
}

func renderTUIReview(app *bootstrap.App, cmd *cobra.Command, raw string) error {
	target := strings.TrimSpace(raw)
	review, err := app.CodeService.Review(context.Background(), target, false)
	if err != nil {
		return err
	}
	renderCodeReview(app, cmd, review)
	return nil
}
