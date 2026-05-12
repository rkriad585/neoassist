package code

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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

func mustRun(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, string(output))
	}
}
