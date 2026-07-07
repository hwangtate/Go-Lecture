package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("Couldn't find the job")

type Store interface {
	Add(ctx context.Context, title string) (Task, error)
	List(ctx context.Context, includeDone bool) ([]Task, error)
	MarkDone(ctx context.Context, id int64) error
	Delete(ctx context.Context, id int64) error
	Close() error
}

type sqliteStore struct {
	db *sql.DB
}

func NewSQLiteStore(path string) (Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")

	if err != nil {
		return nil, fmt.Errorf("DB Open: %w", err)
	}
	db.SetMaxOpenConns(1)

	const schema = `
	CREATE TABLE IF NOT EXISTS tasks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL CHECK(length(title) > 0),
	done INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL );
	CREATE INDEX IF NOT EXISTS idx_tasks_done ON tasks(done);`

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("Schema Create: %w", err)
	}
	return &sqliteStore{db: db}, nil
}

func (s *sqliteStore) Close() error {
	return s.db.Close()
}

func (s *sqliteStore) Add(ctx context.Context, title string) (Task, error) {
	now := time.Now()
	res, err := s.db.ExecContext(
		ctx,
		`INSERT INTO tasks (title, done, created_at) VALUES (?, 0, ?)`,
		title, now.Format(time.RFC3339),
	)

	if err != nil {
		return Task{}, fmt.Errorf("Add: %w", err)
	}

	id, _ := res.LastInsertId()
	return Task{ID: id, Title: title, CreatedAt: now}, nil
}

func (s *sqliteStore) List(ctx context.Context, includeDone bool) ([]Task, error) {
	q := `SELECT id, title, done, created_at FROM tasks`
	if !includeDone {
		q += ` WHERE done = 0`
	}
	q += ` ORDER BY id`

	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("List: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var (
			t       Task
			doneInt int
			created string
		)
		if err := rows.Scan(&t.ID, &t.Title, &doneInt, &created); err != nil {
			return nil, fmt.Errorf("행 스캔: %w", err)
		}
		t.Done = doneInt == 1
		t.CreatedAt, _ = time.Parse(time.RFC3339, created)
		tasks = append(tasks, t)
	}

	return tasks, rows.Err()
}

func (s *sqliteStore) MarkDone(ctx context.Context, id int64) error {
	return s.affectOne(ctx, `UPDATE tasks SET done = 1 WHERE id = ?`, id)
}

func (s *sqliteStore) Delete(ctx context.Context, id int64) error {
	return s.affectOne(ctx, `DELETE FROM tasks WHERE id = ?`, id)
}

func (s *sqliteStore) affectOne(ctx context.Context, query string, id int64) error {
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("실행: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("id %d: %w", id, ErrNotFound)
	}
	return nil
}
