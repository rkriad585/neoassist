package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"neoassist/internal/app/backup"
	"neoassist/internal/bootstrap"
)

func newBackupCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "backup",
		Short: "Export, inspect, and import NeoAssist data archives",
	}

	var exportStdout bool
	exportCmd := &cobra.Command{
		Use:   "export [path]",
		Short: "Export aliases, snippets, history, and profiles as JSON",
		Args:  cobra.MaximumNArgs(1),
		Example: `  neoassist backup export backup.json
  neoassist backup export --stdout > neoassist-backup.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			archive, err := app.BackupService.Export(context.Background())
			if err != nil {
				return err
			}
			contents, err := json.MarshalIndent(archive, "", "  ")
			if err != nil {
				return fmt.Errorf("marshal backup archive: %w", err)
			}

			if exportStdout || len(args) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), string(contents))
				return nil
			}

			targetPath, err := filepath.Abs(args[0])
			if err != nil {
				return fmt.Errorf("resolve backup path: %w", err)
			}
			if err := writeFileAtomic(targetPath, append(contents, '\n'), 0o644); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success("Backup exported successfully."))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.KeyValue([][2]string{
				{"Path", targetPath},
				{"Aliases", strconv.Itoa(len(archive.Aliases))},
				{"Snippets", strconv.Itoa(len(archive.Snippets))},
				{"History", strconv.Itoa(len(archive.History))},
				{"Profiles", strconv.Itoa(len(archive.Config.Profiles))},
			}))
			return nil
		},
	}
	exportCmd.Flags().BoolVar(&exportStdout, "stdout", false, "Write the backup archive to stdout")

	inspectCmd := &cobra.Command{
		Use:   "inspect <path>",
		Short: "Inspect a backup archive before importing it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			archive, err := backup.ReadArchive(args[0])
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Backup archive", app.Renderer.KeyValue([][2]string{
				{"Version", archive.Version},
				{"Exported", archive.ExportedAt.Format("2006-01-02 15:04:05 MST")},
				{"Active profile", archive.Config.ActiveProfile},
				{"Aliases", strconv.Itoa(len(archive.Aliases))},
				{"Snippets", strconv.Itoa(len(archive.Snippets))},
				{"History", strconv.Itoa(len(archive.History))},
				{"Profiles", strconv.Itoa(len(archive.Config.Profiles))},
			})))
			return nil
		},
	}

	var includeConfig bool
	var includeHistory bool
	importCmd := &cobra.Command{
		Use:   "import <path>",
		Short: "Import a backup archive into the current NeoAssist home",
		Args:  cobra.ExactArgs(1),
		Example: `  neoassist backup import backup.json
  neoassist backup import backup.json --include-config`,
		RunE: func(cmd *cobra.Command, args []string) error {
			archive, err := backup.ReadArchive(args[0])
			if err != nil {
				return err
			}
			summary, err := app.BackupService.Import(context.Background(), archive, backup.ImportOptions{
				IncludeConfig:  includeConfig,
				IncludeHistory: includeHistory,
			})
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success("Backup imported successfully."))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.KeyValue([][2]string{
				{"Aliases", strconv.Itoa(summary.Aliases)},
				{"Snippets", strconv.Itoa(summary.Snippets)},
				{"History", strconv.Itoa(summary.History)},
				{"Profiles", strconv.Itoa(summary.Profiles)},
				{"Config applied", strconv.FormatBool(includeConfig)},
			}))
			return nil
		},
	}
	importCmd.Flags().BoolVar(&includeConfig, "include-config", false, "Merge profiles and top-level configuration from the archive")
	importCmd.Flags().BoolVar(&includeHistory, "include-history", true, "Import archived command history entries")

	command.AddCommand(exportCmd, inspectCmd, importCmd)
	return command
}
