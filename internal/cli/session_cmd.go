package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"neoassist/internal/app/session"
	"neoassist/internal/bootstrap"
)

func newSessionCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "session",
		Short: "Inspect, resume, and export persistent agent sessions",
	}

	var listLimit int
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List recent agent sessions",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := app.SessionService.List(context.Background(), listLimit)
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
					item.Shell,
					item.CWD,
					item.UpdatedAt.Local().Format(time.RFC3339),
				})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Agent sessions"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Status", "Title", "Shell", "CWD", "Updated"}, rows))
			return nil
		},
	}
	listCmd.Flags().IntVar(&listLimit, "limit", 20, "Maximum number of sessions to show")

	var searchLimit int
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search sessions and timeline events",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := app.SessionService.Search(context.Background(), stringsTrimArgs(args), searchLimit)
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
					item.UpdatedAt.Local().Format(time.RFC3339),
				})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Session matches"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Status", "Title", "Objective", "Updated"}, rows))
			return nil
		},
	}
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum number of matching sessions to show")

	var showLimit int
	showCmd := &cobra.Command{
		Use:   "show <session-id>",
		Short: "Show a session and its event timeline",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseSessionID(args[0])
			if err != nil {
				return err
			}
			record, err := app.SessionService.Get(context.Background(), id)
			if err != nil {
				return err
			}
			events, err := app.SessionService.Events(context.Background(), id, showLimit)
			if err != nil {
				return err
			}
			renderSession(app, cmd, record)
			renderSessionEvents(app, cmd, events)
			return nil
		},
	}
	showCmd.Flags().IntVar(&showLimit, "events", 50, "Maximum number of timeline events to show")

	resumeCmd := &cobra.Command{
		Use:   "resume <session-id>",
		Short: "Mark a session active and show its recent timeline",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseSessionID(args[0])
			if err != nil {
				return err
			}
			record, events, err := app.SessionService.Resume(context.Background(), id)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Session %d resumed.", record.ID)))
			renderSession(app, cmd, record)
			renderSessionEvents(app, cmd, events)
			return nil
		},
	}

	var forkTitle string
	forkCmd := &cobra.Command{
		Use:   "fork <session-id>",
		Short: "Create a new session from an existing session objective",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseSessionID(args[0])
			if err != nil {
				return err
			}
			record, err := app.SessionService.Fork(context.Background(), id, forkTitle)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Created session %d from session %d.", record.ID, id)))
			renderSession(app, cmd, record)
			return nil
		},
	}
	forkCmd.Flags().StringVar(&forkTitle, "title", "", "Optional title for the forked session")

	var exportOutput string
	exportCmd := &cobra.Command{
		Use:   "export <session-id>",
		Short: "Export a session timeline as JSON",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseSessionID(args[0])
			if err != nil {
				return err
			}
			payload, err := app.SessionService.Export(context.Background(), id)
			if err != nil {
				return err
			}
			encoded, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				return fmt.Errorf("encode session export: %w", err)
			}
			if strings.TrimSpace(exportOutput) != "" {
				targetPath, err := resolveUserOutputPath(exportOutput)
				if err != nil {
					return err
				}
				if err := writeFileAtomic(targetPath, encoded, 0o644); err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success(fmt.Sprintf("Exported session %d to %s.", id, targetPath)))
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), string(encoded))
			return nil
		},
	}
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "Write the JSON export to a file")

	command.AddCommand(listCmd, searchCmd, showCmd, resumeCmd, forkCmd, exportCmd)
	return command
}

func parseSessionID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse session id: %w", err)
	}
	if id <= 0 {
		return 0, fmt.Errorf("session id must be positive")
	}
	return id, nil
}

func renderSession(app *bootstrap.App, cmd *cobra.Command, record session.Record) {
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Agent session", app.Renderer.KeyValue([][2]string{
		{"ID", fmt.Sprintf("%d", record.ID)},
		{"Status", record.Status},
		{"Title", record.Title},
		{"Objective", record.Objective},
		{"Shell", record.Shell},
		{"CWD", record.CWD},
		{"Created", record.CreatedAt.Local().Format(time.RFC3339)},
		{"Updated", record.UpdatedAt.Local().Format(time.RFC3339)},
	})))
}

func renderSessionEvents(app *bootstrap.App, cmd *cobra.Command, events []session.Event) {
	if len(events) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No timeline events recorded for this session."))
		return
	}
	rows := make([][]string, 0, len(events))
	for _, event := range events {
		rows = append(rows, []string{
			fmt.Sprintf("%d", event.ID),
			event.Type,
			event.Summary,
			event.CreatedAt.Local().Format(time.RFC3339),
		})
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Timeline"))
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"ID", "Type", "Summary", "Created"}, rows))
}
