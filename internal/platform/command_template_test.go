package platform

import "testing"

func TestResolveCommandTemplateWithPositionalArgs(t *testing.T) {
	resolved, err := ResolveCommandTemplate("kubectl logs {1} -n {2}", "bash", []string{"api-77f", "staging"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved != "kubectl logs 'api-77f' -n 'staging'" {
		t.Fatalf("unexpected resolved command %q", resolved)
	}
}

func TestResolveCommandTemplateAppendsArgsWhenNoPlaceholdersExist(t *testing.T) {
	resolved, err := ResolveCommandTemplate("docker compose logs", "powershell", []string{"web api"})
	if err != nil {
		t.Fatal(err)
	}
	if resolved != "docker compose logs 'web api'" {
		t.Fatalf("unexpected resolved command %q", resolved)
	}
}

func TestResolveCommandTemplateFailsWhenPositionalArgMissing(t *testing.T) {
	if _, err := ResolveCommandTemplate("kubectl logs {1} -n {2}", "bash", []string{"api-77f"}); err == nil {
		t.Fatal("expected missing argument error")
	}
}
