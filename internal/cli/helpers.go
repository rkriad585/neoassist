package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"neoassist/internal/bootstrap"
	"neoassist/internal/config"
)

func stringsTrim(value string) string {
	return strings.TrimSpace(value)
}

func stringsTrimArgs(values []string) string {
	return stringsTrim(strings.Join(values, " "))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if stringsTrim(value) != "" {
			return stringsTrim(value)
		}
	}
	return ""
}

func isInteractive(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func readSnippetBody(out io.Writer) (string, error) {
	if isInteractive(os.Stdin) {
		fmt.Fprintln(out, "Paste snippet body, then finish with Ctrl+Z and Enter on Windows or Ctrl+D on Linux/macOS.")
	}

	contents, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}

	body := stringsTrim(string(contents))
	if body == "" {
		return "", fmt.Errorf("snippet body is required via --body, trailing argument, or stdin")
	}
	return body, nil
}

func renderAIResponse(app *bootstrap.App, out io.Writer, title, body string) {
	fmt.Fprintln(out, app.Renderer.Card(title, body))
}

func tryRenderAIError(app *bootstrap.App, out io.Writer, err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(out, app.Renderer.Warning("AI enhancement unavailable: "+err.Error()))
}

func timedContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), timeout)
}

func aiContextFor(app *bootstrap.App) (context.Context, context.CancelFunc) {
	return timedContext(app.AIService.Status().Timeout)
}

func voiceContextFor(app *bootstrap.App) (context.Context, context.CancelFunc) {
	return timedContext(app.VoiceService.Status().Timeout)
}

func writeFileAtomic(path string, contents []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".neoassist-*")
	if err != nil {
		return fmt.Errorf("create temporary output file: %w", err)
	}
	tempPath := file.Name()
	defer func() { _ = os.Remove(tempPath) }()

	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return fmt.Errorf("write temporary output file: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("flush temporary output file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close temporary output file: %w", err)
	}
	if err := os.Chmod(tempPath, mode); err != nil {
		return fmt.Errorf("set output file permissions: %w", err)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("replace existing output file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("move output file into place: %w", err)
	}
	return nil
}

func resolveUserOutputPath(path string) (string, error) {
	path = stringsTrim(path)
	if path == "" {
		return "", fmt.Errorf("output path is required")
	}
	if filepath.IsAbs(path) || filepath.Dir(path) != "." {
		return filepath.Abs(path)
	}
	dir, err := config.EnsureProjectOutputDir(config.ProjectName)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(path)), nil
}
