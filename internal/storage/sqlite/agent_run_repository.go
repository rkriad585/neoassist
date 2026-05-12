package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	agentapp "neoassist/internal/app/agent"
)

type AgentRunRepository struct {
	db *sql.DB
}

func NewAgentRunRepository(db *sql.DB) *AgentRunRepository {
	return &AgentRunRepository{db: db}
}

func (r *AgentRunRepository) SaveRun(ctx context.Context, record agentapp.RunRecord) (agentapp.RunRecord, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_runs (session_id, goal, command, source, status, shell, cwd, exit_code, duration_ms, summary, stdout, stderr, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`,
		record.SessionID,
		record.Goal,
		record.Command,
		record.Source,
		record.Status,
		record.Shell,
		record.CWD,
		record.ExitCode,
		record.Duration.Milliseconds(),
		record.Summary,
		record.Stdout,
		record.Stderr,
		formatTimestamp(record.CreatedAt),
	)
	if err != nil {
		return agentapp.RunRecord{}, fmt.Errorf("insert agent run: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return agentapp.RunRecord{}, fmt.Errorf("read inserted agent run id: %w", err)
	}
	record.ID = id
	return record, nil
}

func (r *AgentRunRepository) GetRun(ctx context.Context, id int64) (agentapp.RunRecord, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, session_id, goal, command, source, status, shell, cwd, exit_code, duration_ms, summary, stdout, stderr, created_at
		FROM agent_runs
		WHERE id = ?;
	`, id)
	record, err := scanAgentRun(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return agentapp.RunRecord{}, fmt.Errorf("agent run %d was not found", id)
		}
		return agentapp.RunRecord{}, fmt.Errorf("get agent run %d: %w", id, err)
	}
	return record, nil
}

func (r *AgentRunRepository) ListRuns(ctx context.Context, limit int) ([]agentapp.RunRecord, error) {
	query := `
		SELECT id, session_id, goal, command, source, status, shell, cwd, exit_code, duration_ms, summary, stdout, stderr, created_at
		FROM agent_runs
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
		return nil, fmt.Errorf("list agent runs: %w", err)
	}
	defer rows.Close()

	items := make([]agentapp.RunRecord, 0)
	for rows.Next() {
		record, err := scanAgentRun(rows)
		if err != nil {
			return nil, fmt.Errorf("scan agent run row: %w", err)
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agent run rows: %w", err)
	}
	return items, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanAgentRun(row scanner) (agentapp.RunRecord, error) {
	var (
		record     agentapp.RunRecord
		createdAt  string
		durationMS int64
	)
	if err := row.Scan(
		&record.ID,
		&record.SessionID,
		&record.Goal,
		&record.Command,
		&record.Source,
		&record.Status,
		&record.Shell,
		&record.CWD,
		&record.ExitCode,
		&durationMS,
		&record.Summary,
		&record.Stdout,
		&record.Stderr,
		&createdAt,
	); err != nil {
		return agentapp.RunRecord{}, err
	}
	record.CreatedAt = parseTimestamp(createdAt)
	record.Duration = time.Duration(durationMS) * time.Millisecond
	return record, nil
}
