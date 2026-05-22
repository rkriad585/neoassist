package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	codeapp "neoassist/internal/app/code"
	"neoassist/internal/bootstrap"
)

func newCodeCmd(app *bootstrap.App) *cobra.Command {
	command := &cobra.Command{
		Use:   "code",
		Short: "Inspect a workspace and generate code-focused change plans",
		Long: stringsTrim(`
NeoAssist code mode is workspace-aware. It can map the repository, search files,
show excerpts, and draft a focused change plan for a coding task.
`),
	}

	var root string

	mapCmd := &cobra.Command{
		Use:   "map",
		Short: "Summarize the workspace structure",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := codeServiceForRoot(app, root)
			repoMap, err := svc.Map(context.Background(), 80)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Workspace map", app.Renderer.KeyValue([][2]string{
				{"Root", repoMap.Root},
				{"Files", strconv.Itoa(repoMap.TotalFiles)},
				{"Bytes", humanBytes(repoMap.TotalBytes)},
			})))
			if len(repoMap.ByExtension) > 0 {
				rows := make([][]string, 0, minInt(len(repoMap.ByExtension), 8))
				for _, item := range repoMap.ByExtension {
					rows = append(rows, []string{item.Extension, strconv.Itoa(item.Count), humanBytes(item.Bytes)})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Extensions"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Ext", "Files", "Bytes"}, rows))
			}
			if len(repoMap.Files) > 0 {
				rows := make([][]string, 0, len(repoMap.Files))
				for _, file := range repoMap.Files {
					rows = append(rows, []string{file.Path, file.Extension, humanBytes(file.Size)})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Largest tracked files"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Path", "Ext", "Size"}, rows))
			}
			return nil
		},
	}
	mapCmd.Flags().StringVar(&root, "root", "", "Workspace root to inspect")

	var searchLimit int
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search workspace files for matching text",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := codeServiceForRoot(app, root)
			matches, err := svc.Search(context.Background(), stringsTrimArgs(args), searchLimit)
			if err != nil {
				return err
			}
			if len(matches) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("No file matches found."))
				return nil
			}
			rows := make([][]string, 0, len(matches))
			for _, match := range matches {
				rows = append(rows, []string{match.Path, strconv.Itoa(match.Line), match.Snippet})
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Search matches"))
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Path", "Line", "Snippet"}, rows))
			return nil
		},
	}
	searchCmd.Flags().StringVar(&root, "root", "", "Workspace root to inspect")
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum matches to show")

	var showRoot string
	var startLine int
	var lineCount int
	showCmd := &cobra.Command{
		Use:   "show <path>",
		Short: "Show a file excerpt with line numbers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := codeServiceForRoot(app, showRoot)
			excerpt, err := svc.Show(context.Background(), args[0], startLine, lineCount)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("File excerpt", app.Renderer.KeyValue([][2]string{
				{"Path", excerpt.Path},
				{"Lines", fmt.Sprintf("%d-%d of %d", excerpt.StartLine, excerpt.EndLine, excerpt.TotalLines)},
			})))
			for _, line := range excerpt.Lines {
				fmt.Fprintf(cmd.OutOrStdout(), "%6d  %s\n", line.Number, line.Text)
			}
			return nil
		},
	}
	showCmd.Flags().StringVar(&showRoot, "root", "", "Workspace root to inspect")
	showCmd.Flags().IntVar(&startLine, "start-line", 1, "First line to show")
	showCmd.Flags().IntVar(&lineCount, "lines", 40, "Number of lines to show")

	var planRoot string
	var planAI bool
	planCmd := &cobra.Command{
		Use:   "plan <goal>",
		Short: "Draft a code-focused change plan for the current workspace",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := codeServiceForRoot(app, planRoot)
			plan, err := svc.Draft(context.Background(), stringsTrimArgs(args), planAI)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Code plan", app.Renderer.KeyValue([][2]string{
				{"Goal", plan.Goal},
				{"Summary", plan.Summary},
				{"AI", strconv.FormatBool(plan.UsedAI)},
			})))
			if len(plan.Files) > 0 {
				rows := make([][]string, 0, len(plan.Files))
				for _, file := range plan.Files {
					rows = append(rows, []string{file.Path, file.Risk, file.Reason})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Likely files"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Path", "Risk", "Reason"}, rows))
			}
			if len(plan.Commands) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Suggested commands"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(plan.Commands))
			}
			if len(plan.Risks) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Risks"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(plan.Risks))
			}
			if len(plan.Matches) > 0 {
				rows := make([][]string, 0, len(plan.Matches))
				for _, match := range plan.Matches {
					rows = append(rows, []string{match.Path, strconv.Itoa(match.Line), match.Snippet})
				}
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Content matches"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Path", "Line", "Snippet"}, rows))
			}
			return nil
		},
	}
	planCmd.Flags().StringVar(&planRoot, "root", "", "Workspace root to inspect")
	planCmd.Flags().BoolVar(&planAI, "ai", false, "Ask the configured AI provider for a structured code plan")

	var (
		diffRoot    string
		diffCached  bool
		diffUnified int
	)
	diffCmd := &cobra.Command{
		Use:   "diff [path]",
		Short: "Show a git diff for the current workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := codeServiceForRoot(app, diffRoot)
			target := ""
			if len(args) == 1 {
				target = args[0]
			}
			diff, err := svc.Diff(context.Background(), target, diffCached, diffUnified)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Workspace diff", app.Renderer.KeyValue([][2]string{
				{"Root", diff.Root},
				{"Path", firstNonEmpty(diff.Path, "all files")},
				{"Cached", strconv.FormatBool(diff.Cached)},
				{"Unified", strconv.Itoa(diff.Unified)},
				{"Files", strconv.Itoa(len(diff.Files))},
			})))
			if len(diff.Files) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Changed files"))
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(diff.Files))
			}
			if diff.Text != "" {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Patch"))
				fmt.Fprintln(cmd.OutOrStdout(), diff.Text)
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted("No diff output was produced."))
			}
			if diff.Truncated {
				fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Warning("Diff output was truncated to keep terminal output readable."))
			}
			return nil
		},
	}
	diffCmd.Flags().StringVar(&diffRoot, "root", "", "Workspace root to inspect")
	diffCmd.Flags().BoolVar(&diffCached, "cached", false, "Show staged changes instead of unstaged changes")
	diffCmd.Flags().IntVar(&diffUnified, "unified", 3, "Number of context lines in the patch")

	var (
		reviewRoot   string
		reviewCached bool
	)
	reviewCmd := &cobra.Command{
		Use:   "review [path]",
		Short: "Review workspace changes for common risks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := ""
			if len(args) == 1 {
				target = args[0]
			}
			review, err := codeServiceForRoot(app, reviewRoot).Review(context.Background(), target, reviewCached)
			if err != nil {
				return err
			}
			renderCodeReview(app, cmd, review)
			return nil
		},
	}
	reviewCmd.Flags().StringVar(&reviewRoot, "root", "", "Workspace root to inspect")
	reviewCmd.Flags().BoolVar(&reviewCached, "cached", false, "Review staged changes instead of unstaged changes")

	var patchRoot string
	var patchCached bool
	patchCmd := &cobra.Command{
		Use:   "patch",
		Short: "Validate or apply a unified diff inside the workspace",
		Long: stringsTrim(`
Patch commands validate file paths before invoking git apply. Use "-" as the
patch file to read a unified diff from stdin.
`),
	}
	patchCmd.PersistentFlags().StringVar(&patchRoot, "root", "", "Workspace root to inspect")
	patchCmd.PersistentFlags().BoolVar(&patchCached, "cached", false, "Validate or apply the patch against the Git index")

	patchCheckCmd := &cobra.Command{
		Use:   "check <patch-file|->",
		Short: "Validate that a patch applies cleanly",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contents, err := readPatchInput(cmd, args[0])
			if err != nil {
				return err
			}
			result, err := codeServiceForRoot(app, patchRoot).CheckPatch(context.Background(), contents, patchCached)
			renderPatchResult(app, cmd, result)
			return err
		},
	}

	patchApplyCmd := &cobra.Command{
		Use:   "apply <patch-file|->",
		Short: "Apply a validated patch to the workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contents, err := readPatchInput(cmd, args[0])
			if err != nil {
				return err
			}
			result, err := codeServiceForRoot(app, patchRoot).ApplyPatch(context.Background(), contents, patchCached)
			renderPatchResult(app, cmd, result)
			return err
		},
	}
	patchCmd.AddCommand(patchCheckCmd, patchApplyCmd)

	command.AddCommand(mapCmd, searchCmd, showCmd, planCmd, diffCmd, reviewCmd, patchCmd)
	return command
}

func codeServiceForRoot(app *bootstrap.App, root string) *codeapp.Service {
	if strings.TrimSpace(root) != "" {
		return codeapp.NewService(root, app.AIService)
	}
	if app.CodeService != nil {
		return app.CodeService
	}
	return codeapp.NewService("", app.AIService)
}

func humanBytes(value int64) string {
	switch {
	case value >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(value)/float64(1<<30))
	case value >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(value)/float64(1<<20))
	case value >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(value)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", value)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func readPatchInput(cmd *cobra.Command, path string) (string, error) {
	if strings.TrimSpace(path) == "-" {
		contents, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", fmt.Errorf("read patch from stdin: %w", err)
		}
		return string(contents), nil
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read patch file: %w", err)
	}
	return string(contents), nil
}

func renderPatchResult(app *bootstrap.App, cmd *cobra.Command, result codeapp.PatchResult) {
	status := "failed"
	switch {
	case result.Applied:
		status = "applied"
	case result.OK:
		status = "valid"
	}
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Workspace patch", app.Renderer.KeyValue([][2]string{
		{"Root", result.Root},
		{"Status", status},
		{"Check only", strconv.FormatBool(result.CheckOnly)},
		{"Cached", strconv.FormatBool(result.Cached)},
		{"Files", strconv.Itoa(len(result.Files))},
	})))
	if len(result.Files) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Patch files"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(result.Files))
	}
	if strings.TrimSpace(result.Output) != "" {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("git apply output"))
		fmt.Fprintln(cmd.OutOrStdout(), result.Output)
	}
}

func renderCodeReview(app *bootstrap.App, cmd *cobra.Command, review codeapp.ReviewResult) {
	fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Card("Code review", app.Renderer.KeyValue([][2]string{
		{"Root", review.Root},
		{"Path", firstNonEmpty(review.Path, "all files")},
		{"Cached", strconv.FormatBool(review.Cached)},
		{"Summary", review.Summary},
	})))
	if review.Empty {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Muted("No changes to review."))
		return
	}
	if len(review.Files) > 0 {
		rows := make([][]string, 0, len(review.Files))
		for _, file := range review.Files {
			rows = append(rows, []string{
				file.Path,
				file.Risk,
				strconv.Itoa(file.Hunks),
				fmt.Sprintf("+%d/-%d", file.Additions, file.Deletions),
			})
		}
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Changed files"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Path", "Risk", "Hunks", "Lines"}, rows))
	}
	if len(review.Findings) > 0 {
		rows := make([][]string, 0, len(review.Findings))
		for _, finding := range review.Findings {
			location := finding.Path
			if finding.Line > 0 {
				location = fmt.Sprintf("%s:%d", finding.Path, finding.Line)
			}
			rows = append(rows, []string{finding.Severity, location, finding.Title, finding.Detail})
		}
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Findings"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Table([]string{"Severity", "Location", "Title", "Detail"}, rows))
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Success("No deterministic findings."))
	}
	if len(review.Commands) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Section("Suggested validation"))
		fmt.Fprintln(cmd.OutOrStdout(), app.Renderer.Bullets(review.Commands))
	}
}
