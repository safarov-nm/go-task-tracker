package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	CreatedAt   string `json:"created_at"`
}

type PostgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) Create(ctx context.Context, title, description string) (Task, error) {
	var t Task
	err := r.db.QueryRow(ctx,
		`INSERT INTO tasks (title, description) VALUES ($1, $2)
		 RETURNING id, title, description, completed, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		title, description,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)
	return t, err
}

func (r *PostgresRepo) GetByID(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := r.db.QueryRow(ctx,
		`SELECT id, title, description, completed, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM tasks WHERE id = $1`,
		id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (r *PostgresRepo) List(ctx context.Context) ([]Task, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, title, description, completed, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM tasks ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *PostgresRepo) Update(ctx context.Context, id int64, title, description string) (Task, error) {
	var t Task
	err := r.db.QueryRow(ctx,
		`UPDATE tasks SET title = $1, description = $2 WHERE id = $3
		 RETURNING id, title, description, completed, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		title, description, id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (r *PostgresRepo) Complete(ctx context.Context, id int64) (Task, error) {
	var t Task
	err := r.db.QueryRow(ctx,
		`UPDATE tasks SET completed = true WHERE id = $1
		 RETURNING id, title, description, completed, to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (r *PostgresRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
