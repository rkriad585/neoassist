package sqlite

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestOpenMigratesLegacyAgentRunsSessionID(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE agent_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			goal TEXT NOT NULL DEFAULT '',
			command TEXT NOT NULL,
			source TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			shell TEXT NOT NULL,
			cwd TEXT NOT NULL DEFAULT '',
			exit_code INTEGER NOT NULL,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			summary TEXT NOT NULL DEFAULT '',
			stdout TEXT NOT NULL DEFAULT '',
			stderr TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);
		INSERT INTO agent_runs (goal, command, source, status, shell, cwd, exit_code, duration_ms, summary, stdout, stderr, created_at)
		VALUES ('legacy goal', 'git status', 'manual', 'success', 'powershell', '.', 0, 1, 'legacy', '', '', '2026-05-22T00:00:00Z');
	`)
	if err != nil {
		_ = db.Close()
		t.Fatalf("create legacy schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer func() { _ = store.Close() }()

	if !columnExists(t, store.DB(), "agent_runs", "session_id") {
		t.Fatalf("expected agent_runs.session_id to be added")
	}
	if !indexExists(t, store.DB(), "idx_agent_runs_session_id") {
		t.Fatalf("expected session_id index to be created after column migration")
	}

	var sessionID int
	if err := store.DB().QueryRow(`SELECT session_id FROM agent_runs WHERE command = 'git status';`).Scan(&sessionID); err != nil {
		t.Fatalf("read migrated session_id: %v", err)
	}
	if sessionID != 0 {
		t.Fatalf("expected legacy run session_id default 0, got %d", sessionID)
	}
}

func columnExists(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `);`)
	if err != nil {
		t.Fatalf("inspect table %s: %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal any
			pk         int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &pk); err != nil {
			t.Fatalf("scan table info: %v", err)
		}
		if name == column {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table info: %v", err)
	}
	return false
}

func indexExists(t *testing.T, db *sql.DB, index string) bool {
	t.Helper()
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'index' AND name = ?;`, index).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatalf("inspect index %s: %v", index, err)
	}
	return name == index
}
