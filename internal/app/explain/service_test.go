package explain

import "testing"

func TestAnalyzeDetectsCommandNotFound(t *testing.T) {
	service := NewService()

	report := service.Analyze("inline", "'rg' is not recognized as an internal or external command")

	if len(report.Issues) == 0 {
		t.Fatal("expected at least one issue")
	}
	if report.Issues[0].ID != "command-not-found" {
		t.Fatalf("expected command-not-found issue, got %q", report.Issues[0].ID)
	}
}

func TestAnalyzeDetectsPortConflict(t *testing.T) {
	service := NewService()

	report := service.Analyze("inline", "listen tcp 0.0.0.0:3000: bind: address already in use")

	if len(report.Issues) == 0 {
		t.Fatal("expected at least one issue")
	}
	found := false
	for _, issue := range report.Issues {
		if issue.ID == "port-conflict" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected port-conflict issue")
	}
}

func TestAnalyzeDetectsPowerShellMissingFile(t *testing.T) {
	service := NewService()

	report := service.Analyze("inline", "Get-Content : Cannot find path 'C:\\repo\\missing-file.txt' because it does not exist.\nFullyQualifiedErrorId : PathNotFound")

	if len(report.Issues) == 0 {
		t.Fatal("expected at least one issue")
	}
	found := false
	for _, issue := range report.Issues {
		if issue.ID == "missing-file" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected missing-file issue")
	}
}
