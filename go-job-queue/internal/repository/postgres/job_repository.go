package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go-job-queue/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobRepository struct {
	db *pgxpool.Pool
}

func NewJobRepository(db *pgxpool.Pool) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) Create(
	ctx context.Context,
	input domain.CreateJobInput,
	idempotencyKey string,
) (*domain.Job, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Check whether this request was already processed.
	if idempotencyKey != "" {
		var existingID uuid.UUID

		err := tx.QueryRow(ctx,
			`SELECT job_id FROM idempotency_keys WHERE key = $1`,
			idempotencyKey,
		).Scan(&existingID)

		if err == nil {
			job, err := getJob(ctx, tx, existingID)
			if err != nil {
				return nil, false, err
			}

			return job, true, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("check idempotency key: %w", err)
		}
	}

	var job domain.Job

	err = tx.QueryRow(ctx, `
		INSERT INTO jobs (
			queue_name,
			job_type,
			payload,
			priority,
			max_attempts,
			available_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING
			id, queue_name, job_type, payload, status,
			priority, attempts, max_attempts, available_at,
			last_error, result, created_at, updated_at, completed_at
	`,
		input.QueueName,
		input.JobType,
		input.Payload,
		input.Priority,
		input.MaxAttempts,
		input.AvailableAt,
	).Scan(
		&job.ID,
		&job.QueueName,
		&job.JobType,
		&job.Payload,
		&job.Status,
		&job.Priority,
		&job.Attempts,
		&job.MaxAttempts,
		&job.AvailableAt,
		&job.LastError,
		&job.Result,
		&job.CreatedAt,
		&job.UpdatedAt,
		&job.CompletedAt,
	)

	if err != nil {
		if isForeignKeyViolation(err) {
			return nil, false, domain.ErrQueueNotFound
		}
		return nil, false, fmt.Errorf("insert job: %w", err)
	}

	if idempotencyKey != "" {
		tag, err := tx.Exec(ctx, `
			INSERT INTO idempotency_keys (key, job_id)
			VALUES ($1, $2)
			ON CONFLICT (key) DO NOTHING
		`, idempotencyKey, job.ID)

		if err != nil {
			return nil, false, fmt.Errorf("insert idempotency key: %w", err)
		}

		if tag.RowsAffected() == 0 {
			// Another concurrent request used this key.
			// Roll back this newly created job and return the original.
			var existingID uuid.UUID

			err := tx.QueryRow(ctx,
				`SELECT job_id FROM idempotency_keys WHERE key = $1`,
				idempotencyKey,
			).Scan(&existingID)

			if err != nil {
				return nil, false, fmt.Errorf("retrieve existing idempotent job: %w", err)
			}

			if err := tx.Rollback(ctx); err != nil {
				return nil, false, fmt.Errorf("rollback duplicate job: %w", err)
			}

			existingJob, err := r.GetByID(ctx, existingID)
			if err != nil {
				return nil, false, err
			}

			return existingJob, true, nil
		}
	}

	eventPayload, err := json.Marshal(map[string]interface{}{
		"job_id":     job.ID,
		"queue_name": job.QueueName,
		"job_type":   job.JobType,
	})

	if err != nil {
		return nil, false, fmt.Errorf("marshal outbox event: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (
			aggregate_id,
			event_type,
			payload
		)
		VALUES ($1, $2, $3)
	`,
		job.ID,
		"job.created",
		eventPayload,
	)

	if err != nil {
		return nil, false, fmt.Errorf("insert outbox event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit job transaction: %w", err)
	}

	return &job, false, nil
}

func (r *JobRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Job, error) {
	job, err := getJob(ctx, r.db, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrJobNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get job: %w", err)
	}

	return job, nil
}

func getJob(
	ctx context.Context,
	queryer interface {
		QueryRow(context.Context, string, ...interface{}) pgx.Row
	},
	id uuid.UUID,
) (*domain.Job, error) {
	var job domain.Job

	err := queryer.QueryRow(ctx, `
		SELECT
			id, queue_name, job_type, payload, status,
			priority, attempts, max_attempts, available_at,
			last_error, result, created_at, updated_at, completed_at
		FROM jobs
		WHERE id = $1
	`, id).Scan(
		&job.ID,
		&job.QueueName,
		&job.JobType,
		&job.Payload,
		&job.Status,
		&job.Priority,
		&job.Attempts,
		&job.MaxAttempts,
		&job.AvailableAt,
		&job.LastError,
		&job.Result,
		&job.CreatedAt,
		&job.UpdatedAt,
		&job.CompletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (r *JobRepository) List(
	ctx context.Context,
	filter domain.JobFilter,
) (*domain.JobList, error) {
	result := &domain.JobList{
		Items:  []domain.Job{},
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}

	var total int64

	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM jobs
		WHERE ($1 = '' OR queue_name = $1)
		  AND ($2 = '' OR status = $2)
	`,
		filter.QueueName,
		string(filter.Status),
	).Scan(&total)

	if err != nil {
		return nil, fmt.Errorf("count jobs: %w", err)
	}

	result.Total = total

	rows, err := r.db.Query(ctx, `
		SELECT
			id, queue_name, job_type, payload, status,
			priority, attempts, max_attempts, available_at,
			last_error, result, created_at, updated_at, completed_at
		FROM jobs
		WHERE ($1 = '' OR queue_name = $1)
		  AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`,
		filter.QueueName,
		string(filter.Status),
		filter.Limit,
		filter.Offset,
	)

	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var job domain.Job

		err := rows.Scan(
			&job.ID,
			&job.QueueName,
			&job.JobType,
			&job.Payload,
			&job.Status,
			&job.Priority,
			&job.Attempts,
			&job.MaxAttempts,
			&job.AvailableAt,
			&job.LastError,
			&job.Result,
			&job.CreatedAt,
			&job.UpdatedAt,
			&job.CompletedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		result.Items = append(result.Items, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return result, nil
}

func (r *JobRepository) ListQueues(
	ctx context.Context,
) ([]domain.Queue, error) {
	rows, err := r.db.Query(ctx, `
		SELECT name, max_concurrency, created_at
		FROM queues
		ORDER BY name ASC
	`)

	if err != nil {
		return nil, fmt.Errorf("list queues: %w", err)
	}
	defer rows.Close()

	queues := make([]domain.Queue, 0)

	for rows.Next() {
		var queue domain.Queue

		if err := rows.Scan(
			&queue.Name,
			&queue.MaxConcurrency,
			&queue.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan queue: %w", err)
		}

		queues = append(queues, queue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate queues: %w", err)
	}

	return queues, nil
}

func isForeignKeyViolation(err error) bool {
	var pgErr interface {
		SQLState() string
	}

	return errors.As(err, &pgErr) && pgErr.SQLState() == "23503"
}
