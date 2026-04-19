package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	// Использую транзакцию
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const taskQuery = `
		INSERT INTO tasks (title, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, description, status, created_at, updated_at
	`
	row := tx.QueryRow(ctx, taskQuery,
		task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	if task.Recurrence != nil {
		if err := insertRecurrence(ctx, tx, created.ID, task.Recurrence); err != nil {
			return nil, err
		}
		created.Recurrence = task.Recurrence
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT
			t.id, t.title, t.description, t.status, t.created_at, t.updated_at,
			tr.type, tr.interval_days, tr.start_date,
			tr.day_of_month, tr.specific_dates, tr.parity
		FROM tasks t
		LEFT JOIN task_recurrences tr ON tr.task_id = t.id
		WHERE t.id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTaskWithRecurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const taskQuery = `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, status, created_at, updated_at
	`
	row := tx.QueryRow(ctx, taskQuery,
		task.Title, task.Description, task.Status, task.UpdatedAt, task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM task_recurrences WHERE task_id = $1`, task.ID); err != nil {
		return nil, err
	}

	if task.Recurrence != nil {
		if err := insertRecurrence(ctx, tx, updated.ID, task.Recurrence); err != nil {
			return nil, err
		}
		updated.Recurrence = task.Recurrence
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context, date *time.Time) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			t.id, t.title, t.description, t.status, t.created_at, t.updated_at,
			tr.type, tr.interval_days, tr.start_date,
			tr.day_of_month, tr.specific_dates, tr.parity
		FROM tasks t
		LEFT JOIN task_recurrences tr ON tr.task_id = t.id
		ORDER BY t.id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []taskdomain.Task
	for rows.Next() {
		task, err := scanTaskWithRecurrence(rows)
		if err != nil {
			return nil, err
		}

		// Если дата фильтра задана и у задачи есть периодичность включаем задачу только если она попадает на эту дату
		if date != nil && task.Recurrence != nil {
			if !task.Recurrence.MatchesDate(*date) {
				continue
			}
		}

		result = append(result, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if result == nil {
		result = []taskdomain.Task{}
	}

	return result, nil
}

type dbTx interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// вставляет запись периодичности для задачи в рамках транзакции.
func insertRecurrence(ctx context.Context, tx dbTx, taskID int64, r *taskdomain.Recurrence) error {
	const q = `
		INSERT INTO task_recurrences
			(task_id, type, interval_days, start_date, day_of_month, specific_dates, parity)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := tx.Exec(ctx, q,
		taskID,
		string(r.Type),
		ptrOf(r.IntervalDays),
		ptrOfTime(r.StartDate),
		ptrOf(r.DayOfMonth),
		r.SpecificDates,
		ptrOf(r.Parity),
	)
	return err
}

type taskScanner interface {
	Scan(dest ...any) error
}

// derefOr разыменовывает указатель; если nil — возвращает zero.
func derefOr[T any](p *T, zero T) T {
	if p == nil {
		return zero
	}
	return *p
}

// ptrOf возвращает указатель на v; если v — нулевое значение типа, возвращает nil.
func ptrOf[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

// ptrOfTime — специализация ptrOf для time.Time, использует IsZero() вместо ==.
func ptrOfTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// читает только поля задачи без периодичности
func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)
	if err := scanner.Scan(
		&task.ID, &task.Title, &task.Description,
		&status, &task.CreatedAt, &task.UpdatedAt,
	); err != nil {
		return nil, err
	}
	task.Status = taskdomain.Status(status)
	return &task, nil
}

// Если периодичности нет поля будут NULL, Recurrence останется nil.
func scanTaskWithRecurrence(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string

		// Все поля периодичности nullable, потому что LEFT JOIN может вернуть NULL
		rType         *string
		intervalDays  *int
		startDate     *time.Time
		dayOfMonth    *int
		specificDates []time.Time
		parity        *string
	)

	if err := scanner.Scan(
		&task.ID, &task.Title, &task.Description,
		&status, &task.CreatedAt, &task.UpdatedAt,
		&rType, &intervalDays, &startDate,
		&dayOfMonth, &specificDates, &parity,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	if rType != nil {
		task.Recurrence = &taskdomain.Recurrence{
			Type:          taskdomain.RecurrenceType(*rType),
			IntervalDays:  derefOr(intervalDays, 0),
			StartDate:     derefOr(startDate, time.Time{}),
			DayOfMonth:    derefOr(dayOfMonth, 0),
			SpecificDates: specificDates,
			Parity:        derefOr(parity, ""),
		}
	}

	return &task, nil
}
