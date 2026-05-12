package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	snippetapp "neoassist/internal/app/snippet"
)

type SnippetRepository struct {
	db *sql.DB
}

func NewSnippetRepository(db *sql.DB) *SnippetRepository {
	return &SnippetRepository{db: db}
}

func (r *SnippetRepository) Save(ctx context.Context, record snippetapp.Record) error {
	query := `
		INSERT INTO snippets (name, body, description, tags, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			body = excluded.body,
			description = excluded.description,
			tags = excluded.tags,
			updated_at = excluded.updated_at;
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		record.Name,
		record.Body,
		record.Description,
		record.Tags,
		formatTimestamp(record.CreatedAt),
		formatTimestamp(record.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("save snippet %q: %w", record.Name, err)
	}
	return nil
}

func (r *SnippetRepository) Get(ctx context.Context, name string) (snippetapp.Record, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, body, description, tags, created_at, updated_at
		FROM snippets
		WHERE name = ?;
	`, name)

	var record snippetapp.Record
	var createdAt string
	var updatedAt string
	if err := row.Scan(&record.ID, &record.Name, &record.Body, &record.Description, &record.Tags, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return snippetapp.Record{}, fmt.Errorf("snippet %q was not found", name)
		}
		return snippetapp.Record{}, fmt.Errorf("get snippet %q: %w", name, err)
	}

	record.CreatedAt = parseTimestamp(createdAt)
	record.UpdatedAt = parseTimestamp(updatedAt)
	return record, nil
}

func (r *SnippetRepository) List(ctx context.Context) ([]snippetapp.Record, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, body, description, tags, created_at, updated_at
		FROM snippets
		ORDER BY name ASC;
	`)
	if err != nil {
		return nil, fmt.Errorf("list snippets: %w", err)
	}
	defer rows.Close()

	records := make([]snippetapp.Record, 0)
	for rows.Next() {
		var record snippetapp.Record
		var createdAt string
		var updatedAt string
		if err := rows.Scan(&record.ID, &record.Name, &record.Body, &record.Description, &record.Tags, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan snippet row: %w", err)
		}
		record.CreatedAt = parseTimestamp(createdAt)
		record.UpdatedAt = parseTimestamp(updatedAt)
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snippets: %w", err)
	}
	return records, nil
}

func (r *SnippetRepository) Search(ctx context.Context, query string) ([]snippetapp.Record, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, body, description, tags, created_at, updated_at
		FROM snippets
		WHERE name LIKE ? OR description LIKE ? OR body LIKE ? OR tags LIKE ?
		ORDER BY name ASC;
	`, "%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%")
	if err != nil {
		return nil, fmt.Errorf("search snippets: %w", err)
	}
	defer rows.Close()

	records := make([]snippetapp.Record, 0)
	for rows.Next() {
		var record snippetapp.Record
		var createdAt string
		var updatedAt string
		if err := rows.Scan(&record.ID, &record.Name, &record.Body, &record.Description, &record.Tags, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan snippet search row: %w", err)
		}
		record.CreatedAt = parseTimestamp(createdAt)
		record.UpdatedAt = parseTimestamp(updatedAt)
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snippet search rows: %w", err)
	}
	return records, nil
}

func (r *SnippetRepository) Delete(ctx context.Context, name string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM snippets WHERE name = ?;`, name)
	if err != nil {
		return fmt.Errorf("delete snippet %q: %w", name, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("snippet %q was not found", name)
	}
	return nil
}
