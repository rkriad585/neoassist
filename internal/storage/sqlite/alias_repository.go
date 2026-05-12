package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	aliasapp "neoassist/internal/app/alias"
)

type AliasRepository struct {
	db *sql.DB
}

func NewAliasRepository(db *sql.DB) *AliasRepository {
	return &AliasRepository{db: db}
}

func (r *AliasRepository) Save(ctx context.Context, record aliasapp.Record) error {
	query := `
		INSERT INTO aliases (name, command, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			command = excluded.command,
			description = excluded.description,
			updated_at = excluded.updated_at;
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		record.Name,
		record.Command,
		record.Description,
		formatTimestamp(record.CreatedAt),
		formatTimestamp(record.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("save alias %q: %w", record.Name, err)
	}
	return nil
}

func (r *AliasRepository) Get(ctx context.Context, name string) (aliasapp.Record, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, command, description, created_at, updated_at
		FROM aliases
		WHERE name = ?;
	`, name)

	var record aliasapp.Record
	var createdAt string
	var updatedAt string
	if err := row.Scan(&record.ID, &record.Name, &record.Command, &record.Description, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return aliasapp.Record{}, fmt.Errorf("alias %q was not found", name)
		}
		return aliasapp.Record{}, fmt.Errorf("get alias %q: %w", name, err)
	}

	record.CreatedAt = parseTimestamp(createdAt)
	record.UpdatedAt = parseTimestamp(updatedAt)
	return record, nil
}

func (r *AliasRepository) List(ctx context.Context) ([]aliasapp.Record, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, command, description, created_at, updated_at
		FROM aliases
		ORDER BY name ASC;
	`)
	if err != nil {
		return nil, fmt.Errorf("list aliases: %w", err)
	}
	defer rows.Close()

	records := make([]aliasapp.Record, 0)
	for rows.Next() {
		var record aliasapp.Record
		var createdAt string
		var updatedAt string
		if err := rows.Scan(&record.ID, &record.Name, &record.Command, &record.Description, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan alias row: %w", err)
		}
		record.CreatedAt = parseTimestamp(createdAt)
		record.UpdatedAt = parseTimestamp(updatedAt)
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate aliases: %w", err)
	}
	return records, nil
}

func (r *AliasRepository) Search(ctx context.Context, query string) ([]aliasapp.Record, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, command, description, created_at, updated_at
		FROM aliases
		WHERE name LIKE ? OR command LIKE ? OR description LIKE ?
		ORDER BY name ASC;
	`, "%"+query+"%", "%"+query+"%", "%"+query+"%")
	if err != nil {
		return nil, fmt.Errorf("search aliases: %w", err)
	}
	defer rows.Close()

	records := make([]aliasapp.Record, 0)
	for rows.Next() {
		var record aliasapp.Record
		var createdAt string
		var updatedAt string
		if err := rows.Scan(&record.ID, &record.Name, &record.Command, &record.Description, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan alias search row: %w", err)
		}
		record.CreatedAt = parseTimestamp(createdAt)
		record.UpdatedAt = parseTimestamp(updatedAt)
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate alias search rows: %w", err)
	}
	return records, nil
}

func (r *AliasRepository) Delete(ctx context.Context, name string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM aliases WHERE name = ?;`, name)
	if err != nil {
		return fmt.Errorf("delete alias %q: %w", name, err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("alias %q was not found", name)
	}
	return nil
}
