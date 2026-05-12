package history

import (
	"context"
	"testing"
)

type historyRepoStub struct {
	entries  []Entry
	imported map[string]struct{}
}

func (s *historyRepoStub) Add(ctx context.Context, entry Entry) error {
	s.entries = append(s.entries, entry)
	if s.imported == nil {
		s.imported = make(map[string]struct{})
	}
	s.imported[s.importKey(entry.Command, entry.Shell, entry.Note)] = struct{}{}
	return nil
}

func (s *historyRepoStub) ExistsImported(ctx context.Context, command, shell, note string) (bool, error) {
	_, ok := s.imported[s.importKey(command, shell, note)]
	return ok, nil
}

func (s *historyRepoStub) List(ctx context.Context, limit int) ([]Entry, error) {
	return s.entries, nil
}

func (s *historyRepoStub) Search(ctx context.Context, query string, limit int) ([]Entry, error) {
	return s.entries, nil
}

func (s *historyRepoStub) importKey(command, shell, note string) string {
	return shell + "\x00" + command + "\x00" + note
}

func TestImportSkipsBlankDuplicateAndPreviouslyImportedCommands(t *testing.T) {
	repo := &historyRepoStub{
		imported: map[string]struct{}{
			"powershell\x00git status\x00import:powershell": {},
		},
	}
	service := NewService(repo)

	summary, err := service.Import(context.Background(), "powershell", []string{
		"git status",
		"git status",
		"docker ps",
		"   ",
	}, "import:powershell")
	if err != nil {
		t.Fatal(err)
	}

	if summary.Imported != 1 {
		t.Fatalf("expected 1 imported command, got %d", summary.Imported)
	}
	if summary.Skipped != 3 {
		t.Fatalf("expected 3 skipped commands, got %d", summary.Skipped)
	}
	if len(repo.entries) != 1 {
		t.Fatalf("expected 1 new history entry, got %d", len(repo.entries))
	}
	if repo.entries[0].Command != "docker ps" {
		t.Fatalf("expected docker ps to be imported, got %q", repo.entries[0].Command)
	}
}
