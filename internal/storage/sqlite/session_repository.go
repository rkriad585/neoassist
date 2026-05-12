package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sessionapp "neoassist/internal/app/session"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, record sessionapp.Record) (sessionapp.Record, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (title, objective, status, shell, cwd, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?);
	`,
		record.Title,
		record.Objective,
		record.Status,
		record.Shell,
		record.CWD,
		formatTimestamp(record.CreatedAt),
		formatTimestamp(record.UpdatedAt),
	)
	if err != nil {
		return sessionapp.Record{}, fmt.Errorf("insert session: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return sessionapp.Record{}, fmt.Errorf("read inserted session id: %w", err)
	}
	record.ID = id
	return record, nil
}

func (r *SessionRepository) Get(ctx context.Context, id int64) (sessionapp.Record, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, title, objective, status, shell, cwd, created_at, updated_at
		FROM sessions
		WHERE id = ?;
	`, id)
	record, err := scanSession(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return sessionapp.Record{}, fmt.Errorf("session %d was not found", id)
		}
		return sessionapp.Record{}, fmt.Errorf("get session %d: %w", id, err)
	}
	return record, nil
}

func (r *SessionRepository) List(ctx context.Context, limit int) ([]sessionapp.Record, error) {
	query := `
		SELECT id, title, objective, status, shell, cwd, created_at, updated_at
		FROM sessions
		ORDER BY updated_at DESC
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
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	items := make([]sessionapp.Record, 0)
	for rows.Next() {
		record, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan session row: %w", err)
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session rows: %w", err)
	}
	return items, nil
}

func (r *SessionRepository) Search(ctx context.Context, query string, limit int) ([]sessionapp.Record, error) {
	sqlQuery := `
		SELECT DISTINCT s.id, s.title, s.objective, s.status, s.shell, s.cwd, s.created_at, s.updated_at
		FROM sessions s
		LEFT JOIN session_events e ON e.session_id = s.id
		WHERE s.title LIKE ? OR s.objective LIKE ? OR s.status LIKE ? OR e.type LIKE ? OR e.summary LIKE ? OR e.payload LIKE ?
		ORDER BY s.updated_at DESC
	`
	like := "%" + query + "%"
	var (
		rows *sql.Rows
		err  error
	)
	if limit > 0 {
		rows, err = r.db.QueryContext(ctx, sqlQuery+` LIMIT ?;`, like, like, like, like, like, like, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, sqlQuery+`;`, like, like, like, like, like, like)
	}
	if err != nil {
		return nil, fmt.Errorf("search sessions: %w", err)
	}
	defer rows.Close()

	items := make([]sessionapp.Record, 0)
	for rows.Next() {
		record, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan session search row: %w", err)
		}
		items = append(items, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session search rows: %w", err)
	}
	return items, nil
}

func (r *SessionRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE sessions
		SET status = ?, updated_at = ?
		WHERE id = ?;
	`, status, formatTimestamp(time.Now().UTC()), id)
	if err != nil {
		return fmt.Errorf("update session %d status: %w", id, err)
	}
	return nil
}

func (r *SessionRepository) AddEvent(ctx context.Context, event sessionapp.Event) (sessionapp.Event, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO session_events (session_id, type, summary, payload, created_at)
		VALUES (?, ?, ?, ?, ?);
	`, event.SessionID, event.Type, event.Summary, event.Payload, formatTimestamp(event.CreatedAt))
	if err != nil {
		return sessionapp.Event{}, fmt.Errorf("insert session event: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return sessionapp.Event{}, fmt.Errorf("read inserted session event id: %w", err)
	}
	event.ID = id
	if _, err := r.db.ExecContext(ctx, `UPDATE sessions SET updated_at = ? WHERE id = ?;`, formatTimestamp(event.CreatedAt), event.SessionID); err != nil {
		return sessionapp.Event{}, fmt.Errorf("touch session after event: %w", err)
	}
	return event, nil
}

func (r *SessionRepository) ListEvents(ctx context.Context, sessionID int64, limit int) ([]sessionapp.Event, error) {
	query := `
		SELECT id, session_id, type, summary, payload, created_at
		FROM session_events
		WHERE session_id = ?
		ORDER BY created_at ASC, id ASC
	`
	var (
		rows *sql.Rows
		err  error
	)
	if limit > 0 {
		rows, err = r.db.QueryContext(ctx, query+` LIMIT ?;`, sessionID, limit)
	} else {
		rows, err = r.db.QueryContext(ctx, query+`;`, sessionID)
	}
	if err != nil {
		return nil, fmt.Errorf("list session events: %w", err)
	}
	defer rows.Close()

	items := make([]sessionapp.Event, 0)
	for rows.Next() {
		event, err := scanSessionEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan session event row: %w", err)
		}
		items = append(items, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session events: %w", err)
	}
	return items, nil
}

func scanSession(row scanner) (sessionapp.Record, error) {
	var (
		record    sessionapp.Record
		createdAt string
		updatedAt string
	)
	if err := row.Scan(
		&record.ID,
		&record.Title,
		&record.Objective,
		&record.Status,
		&record.Shell,
		&record.CWD,
		&createdAt,
		&updatedAt,
	); err != nil {
		return sessionapp.Record{}, err
	}
	record.CreatedAt = parseTimestamp(createdAt)
	record.UpdatedAt = parseTimestamp(updatedAt)
	return record, nil
}

func scanSessionEvent(row scanner) (sessionapp.Event, error) {
	var (
		event     sessionapp.Event
		createdAt string
	)
	if err := row.Scan(
		&event.ID,
		&event.SessionID,
		&event.Type,
		&event.Summary,
		&event.Payload,
		&createdAt,
	); err != nil {
		return sessionapp.Event{}, err
	}
	event.CreatedAt = parseTimestamp(createdAt)
	return event, nil
}
