package code

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceMapSearchShowAndDraft(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "cmd", "main.go"), "package main\n\nfunc main() {\n\tprintln(\"startup\")\n}\n")
	mustWrite(t, filepath.Join(root, "internal", "server", "server.go"), "package server\n\nconst message = \"startup complete\"\n")
	mustWrite(t, filepath.Join(root, "README.md"), "# NeoAssist\n\nstartup notes\n")
	mustWrite(t, filepath.Join(root, "bin", "skip.go"), "package ignored\n")

	service := NewService(root, nil)

	repoMap, err := service.Map(context.Background(), 10)
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if repoMap.TotalFiles != 3 {
		t.Fatalf("expected 3 tracked files, got %d", repoMap.TotalFiles)
	}
	if len(repoMap.Files) != 3 {
		t.Fatalf("expected 3 sample files, got %d", len(repoMap.Files))
	}
	if !containsPath(repoMap.Files, "cmd/main.go") || !containsPath(repoMap.Files, "internal/server/server.go") {
		t.Fatalf("expected repo map to include source files: %#v", repoMap.Files)
	}

	matches, err := service.Search(context.Background(), "startup", 10)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(matches) == 0 || matches[0].Path == "" {
		t.Fatalf("expected search matches, got %#v", matches)
	}
	if matches[0].Path != "cmd/main.go" && matches[0].Path != "internal/server/server.go" && matches[0].Path != "README.md" {
		t.Fatalf("unexpected search path %#v", matches[0])
	}

	excerpt, err := service.Show(context.Background(), "cmd/main.go", 2, 2)
	if err != nil {
		t.Fatalf("show: %v", err)
	}
	if excerpt.TotalLines != 5 {
		t.Fatalf("expected 5 total lines, got %d", excerpt.TotalLines)
	}
	if len(excerpt.Lines) != 2 || excerpt.Lines[0].Number != 2 {
		t.Fatalf("unexpected excerpt %#v", excerpt)
	}

	plan, err := service.Draft(context.Background(), "startup", false)
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if len(plan.Files) == 0 {
		t.Fatalf("expected file suggestions")
	}
	if len(plan.Commands) == 0 {
		t.Fatalf("expected command suggestions")
	}
}

func TestServiceDiff(t *testing.T) {
	root := t.TempDir()
	mustRun(t, root, "git", "init")
	mustRun(t, root, "git", "config", "user.email", "neoassist@example.com")
	mustRun(t, root, "git", "config", "user.name", "NeoAssist")

	mustWrite(t, filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n")
	mustRun(t, root, "git", "add", "main.go")
	mustRun(t, root, "git", "commit", "-m", "initial")

	mustWrite(t, filepath.Join(root, "main.go"), "package main\n\nfunc main() {\n\tprintln(\"changed\")\n}\n")

	service := NewService(root, nil)
	diff, err := service.Diff(context.Background(), "", false, 2)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if len(diff.Files) != 1 || diff.Files[0] != "main.go" {
		t.Fatalf("expected main.go in diff files, got %#v", diff.Files)
	}
	if diff.Text == "" || diff.Truncated {
		t.Fatalf("unexpected diff output %#v", diff)
	}
}

func TestServicePatchCheckAndApply(t *testing.T) {
	root := t.TempDir()
	mustRun(t, root, "git", "init")
	mustRun(t, root, "git", "config", "user.email", "neoassist@example.com")
	mustRun(t, root, "git", "config", "user.name", "NeoAssist")
	mustWrite(t, filepath.Join(root, "main.txt"), "old\n")
	mustRun(t, root, "git", "add", "main.txt")
	mustRun(t, root, "git", "commit", "-m", "initial")
	mustWrite(t, filepath.Join(root, "main.txt"), "new\n")
	patch := mustOutput(t, root, "git", "diff", "--", "main.txt")
	mustWrite(t, filepath.Join(root, "main.txt"), "old\n")

	service := NewService(root, nil)
	check, err := service.CheckPatch(context.Background(), patch, false)
	if err != nil {
		t.Fatalf("check patch: %v", err)
	}
	if len(check.Files) != 1 || check.Files[0] != "main.txt" || !check.CheckOnly || !check.OK || check.Applied {
		t.Fatalf("unexpected check result %#v", check)
	}

	applied, err := service.ApplyPatch(context.Background(), patch, false)
	if err != nil {
		t.Fatalf("apply patch: %v", err)
	}
	if !applied.OK || !applied.Applied {
		t.Fatalf("expected patch to be applied: %#v", applied)
	}
	contents, err := os.ReadFile(filepath.Join(root, "main.txt"))
	if err != nil {
		t.Fatalf("read patched file: %v", err)
	}
	if strings.ReplaceAll(string(contents), "\r\n", "\n") != "new\n" {
		t.Fatalf("expected patched contents, got %q", string(contents))
	}
}

func TestServicePatchRejectsEscapingPath(t *testing.T) {
	service := NewService(t.TempDir(), nil)
	patch := strings.Join([]string{
		"diff --git a/../evil.txt b/../evil.txt",
		"--- a/../evil.txt",
		"+++ b/../evil.txt",
		"@@ -1 +1 @@",
		"-old",
		"+new",
		"",
	}, "\n")

	if _, err := service.CheckPatch(context.Background(), patch, false); err == nil {
		t.Fatalf("expected escaping patch path to be rejected")
	}
}

func TestServiceReviewFindsCommonRisks(t *testing.T) {
	root := t.TempDir()
	mustRun(t, root, "git", "init")
	mustRun(t, root, "git", "config", "user.email", "neoassist@example.com")
	mustRun(t, root, "git", "config", "user.name", "NeoAssist")
	mustWrite(t, filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n")
	mustRun(t, root, "git", "add", "main.go")
	mustRun(t, root, "git", "commit", "-m", "initial")
	mustWrite(t, filepath.Join(root, "main.go"), strings.Join([]string{
		"package main",
		"",
		"import \"fmt\"",
		"",
		"const apiToken = \"secret-value\"",
		"",
		"func main() {",
		"\tfmt.Println(apiToken)",
		"\tpanic(\"boom\")",
		"}",
		"",
	}, "\n"))

	review, err := NewService(root, nil).Review(context.Background(), "", false)
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if review.Empty {
		t.Fatalf("expected review to see changes")
	}
	if len(review.Files) != 1 || review.Files[0].Path != "main.go" {
		t.Fatalf("unexpected review files %#v", review.Files)
	}
	if review.Files[0].Risk != "high" {
		t.Fatalf("expected file risk to reflect high finding, got %#v", review.Files[0])
	}
	if !hasFinding(review.Findings, "high", "Potential secret added") {
		t.Fatalf("expected secret finding, got %#v", review.Findings)
	}
	if !hasFinding(review.Findings, "medium", "New panic path") {
		t.Fatalf("expected panic finding, got %#v", review.Findings)
	}
	if !hasCommand(review.Commands, "go test ./...") {
		t.Fatalf("expected Go validation command, got %#v", review.Commands)
	}
}

func mustWrite(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func containsPath(files []FileStat, target string) bool {
	for _, file := range files {
		if file.Path == target {
			return true
		}
	}
	return false
}

func hasFinding(findings []ReviewFinding, severity, title string) bool {
	for _, finding := range findings {
		if finding.Severity == severity && finding.Title == title {
			return true
		}
	}
	return false
}

func hasCommand(commands []string, target string) bool {
	for _, command := range commands {
		if command == target {
			return true
		}
	}
	return false
}

func mustRun(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, string(output))
	}
}

func mustOutput(t *testing.T, dir string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v", name, args, err)
	}
	return string(output)
}
