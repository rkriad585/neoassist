package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	historyapp "neoassist/internal/app/history"
)

type HistoryRepository struct {
	db *sql.DB
}

func NewHistoryRepository(db *sql.DB) *HistoryRepository {
	return &HistoryRepository{db: db}
}

func (r *HistoryRepository) Add(ctx context.Context, entry historyapp.Entry) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO command_history (command, shell, exit_code, note, created_at)
		VALUES (?, ?, ?, ?, ?);
	`, entry.Command, entry.Shell, entry.ExitCode, entry.Note, formatTimestamp(entry.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert history entry: %w", err)
	}
	return nil
}

func (r *HistoryRepository) ExistsImported(ctx context.Context, command, shell, note string) (bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT 1
		FROM command_history
		WHERE command = ? AND shell = ? AND note = ?
		LIMIT 1;
	`, command, shell, note)

	var marker int
	err := row.Scan(&marker)
	switch {
	case err == nil:
		return true, nil
	case err == sql.ErrNoRows:
		return false, nil
	default:
		return false, fmt.Errorf("check imported history entry: %w", err)
	}
}

func (r *HistoryRepository) List(ctx context.Context, limit int) ([]historyapp.Entry, error) {
	query := `
		SELECT id, command, shell, exit_code, note, created_at
		FROM command_history
		ORDER BY created_at DESC
	`
	var (
		rows *sql.Rows
		err  error
	)
	if limit > 0 {
		rows, err = r.db.QueryContext(ctx, query+` LIMIT ?;`, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, query+`;`)
	}
	if err != nil {
		return nil, fmt.Errorf("list command history: %w", err)
	}
	defer rows.Close()

	return scanHistoryRows(rows)
}

func (r *HistoryRepository) Search(ctx context.Context, query string, limit int) ([]historyapp.Entry, error) {
	baseQuery := `
		SELECT id, command, shell, exit_code, note, created_at
		FROM command_history
		WHERE command LIKE ? OR note LIKE ?
		ORDER BY created_at DESC
	`
	var (
		rows *sql.Rows
		err  error
	)
	if limit > 0 {
		rows, err = r.db.QueryContext(ctx, baseQuery+` LIMIT ?;`, "%"+query+"%", "%"+query+"%", limit)
	} else {
		rows, err = r.db.QueryContext(ctx, baseQuery+`;`, "%"+query+"%", "%"+query+"%")
	}
	if err != nil {
		return nil, fmt.Errorf("search command history: %w", err)
	}
	defer rows.Close()

	return scanHistoryRows(rows)
}

func scanHistoryRows(rows *sql.Rows) ([]historyapp.Entry, error) {
	entries := make([]historyapp.Entry, 0)
	for rows.Next() {
		var entry historyapp.Entry
		var createdAt string
		if err := rows.Scan(&entry.ID, &entry.Command, &entry.Shell, &entry.ExitCode, &entry.Note, &createdAt); err != nil {
			return nil, fmt.Errorf("scan command history row: %w", err)
		}
		entry.CreatedAt = parseTimestamp(createdAt)
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate command history rows: %w", err)
	}
	return entries, nil
}
