package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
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
	const query = `
		INSERT INTO tasks (
			title, description, status, created_at, updated_at, 
			scheduled_at, parent_id, recurrence_type, recurrence_interval, 
			recurrence_day_of_month, recurrence_specific_dates, recurrence_parity
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, title, description, status, created_at, updated_at,
				  scheduled_at, parent_id, recurrence_type, recurrence_interval,
				  recurrence_day_of_month, recurrence_specific_dates, recurrence_parity
	`

	var rType, rParity *string
	var rInterval, rDay *int
	var rDates []time.Time

	if task.Recurrence != nil {
		rType = &task.Recurrence.Type
		rInterval = &task.Recurrence.Interval
		rDay = &task.Recurrence.DayOfMonth
		rDates = task.Recurrence.SpecificDates
		rParity = &task.Recurrence.Parity
	}

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt,
		task.ScheduledAt, task.ParentID, rType, rInterval, rDay, rDates, rParity,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at,
		       scheduled_at, parent_id, recurrence_type, recurrence_interval,
		       recurrence_day_of_month, recurrence_specific_dates, recurrence_parity
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4,
			scheduled_at = $5,
			recurrence_type = $6,
			recurrence_interval = $7,
			recurrence_day_of_month = $8,
			recurrence_specific_dates = $9,
			recurrence_parity = $10
		WHERE id = $11
		RETURNING id, title, description, status, created_at, updated_at,
				  scheduled_at, parent_id, recurrence_type, recurrence_interval,
				  recurrence_day_of_month, recurrence_specific_dates, recurrence_parity
	`

	var rType, rParity *string
	var rInterval, rDay *int
	var rDates []time.Time

	if task.Recurrence != nil {
		rType = &task.Recurrence.Type
		rInterval = &task.Recurrence.Interval
		rDay = &task.Recurrence.DayOfMonth
		rDates = task.Recurrence.SpecificDates
		rParity = &task.Recurrence.Parity
	}

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.UpdatedAt,
		task.ScheduledAt, rType, rInterval, rDay, rDates, rParity,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at,
               scheduled_at, parent_id, recurrence_type, recurrence_interval,
               recurrence_day_of_month, recurrence_specific_dates, recurrence_parity
        FROM tasks
        ORDER BY scheduled_at ASC, id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task            taskdomain.Task
		status          string
		rType, rParity  *string
		rInterval, rDay *int
		rDates          []time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.ScheduledAt,
		&task.ParentID,
		&rType, &rInterval, &rDay, &rDates, &rParity,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	if rType != nil {
		task.Recurrence = &taskdomain.Recurrence{
			Type:          *rType,
			SpecificDates: rDates,
		}
		if rInterval != nil {
			task.Recurrence.Interval = *rInterval
		}
		if rDay != nil {
			task.Recurrence.DayOfMonth = *rDay
		}
		if rParity != nil {
			task.Recurrence.Parity = *rParity
		}
	}

	return &task, nil
}
