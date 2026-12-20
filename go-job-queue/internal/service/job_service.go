package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go-job-queue/internal/domain"
	"go-job-queue/internal/repository/postgres"

	"github.com/google/uuid"
)

type JobService struct {
	repository         *postgres.JobRepository
	defaultMaxAttempts int
}

func NewJobService(
	repository *postgres.JobRepository,
	defaultMaxAttempts int,
) *JobService {
	return &JobService{
		repository:         repository,
		defaultMaxAttempts: defaultMaxAttempts,
	}
}

func (s *JobService) Create(
	ctx context.Context,
	input domain.CreateJobInput,
	idempotencyKey string,
) (*domain.Job, bool, error) {
	input.QueueName = strings.TrimSpace(input.QueueName)
	input.JobType = strings.TrimSpace(input.JobType)

	if input.QueueName == "" {
		return nil, false, fmt.Errorf("%w: queue_name is required", domain.ErrInvalidJob)
	}

	if input.JobType == "" {
		return nil, false, fmt.Errorf("%w: job_type is required", domain.ErrInvalidJob)
	}

	if len(input.JobType) > 150 {
		return nil, false, fmt.Errorf("%w: job_type cannot exceed 150 characters", domain.ErrInvalidJob)
	}

	if len(input.QueueName) > 100 {
		return nil, false, fmt.Errorf("%w: queue_name cannot exceed 100 characters", domain.ErrInvalidJob)
	}

	if len(input.Payload) == 0 || !json.Valid(input.Payload) {
		return nil, false, fmt.Errorf("%w: payload must be valid JSON", domain.ErrInvalidJob)
	}

	if input.Priority < -100 || input.Priority > 100 {
		return nil, false, fmt.Errorf("%w: priority must be between -100 and 100", domain.ErrInvalidJob)
	}

	if input.MaxAttempts == 0 {
		input.MaxAttempts = s.defaultMaxAttempts
	}

	if input.MaxAttempts < 1 || input.MaxAttempts > 100 {
		return nil, false, fmt.Errorf("%w: max_attempts must be between 1 and 100", domain.ErrInvalidJob)
	}

	if input.AvailableAt.IsZero() {
		input.AvailableAt = time.Now().UTC()
	}

	if len(idempotencyKey) > 255 {
		return nil, false, fmt.Errorf("%w: idempotency key cannot exceed 255 characters", domain.ErrInvalidJob)
	}

	return s.repository.Create(ctx, input, idempotencyKey)
}

func (s *JobService) GetByID(
	ctx context.Context,
	id string,
) (*domain.Job, error) {
	jobID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid job ID", domain.ErrInvalidJob)
	}

	return s.repository.GetByID(ctx, jobID)
}

func (s *JobService) List(
	ctx context.Context,
	filter domain.JobFilter,
) (*domain.JobList, error) {
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	if filter.Limit < 1 || filter.Limit > 100 {
		return nil, fmt.Errorf("%w: limit must be between 1 and 100", domain.ErrInvalidFilter)
	}

	if filter.Offset < 0 {
		return nil, fmt.Errorf("%w: offset cannot be negative", domain.ErrInvalidFilter)
	}

	if filter.Status != "" {
		switch filter.Status {
		case domain.JobStatusQueued,
			domain.JobStatusRunning,
			domain.JobStatusRetryWait,
			domain.JobStatusCompleted,
			domain.JobStatusDead,
			domain.JobStatusCancelled:
		default:
			return nil, fmt.Errorf("%w: unsupported job status", domain.ErrInvalidFilter)
		}
	}

	return s.repository.List(ctx, filter)
}

func (s *JobService) ListQueues(
	ctx context.Context,
) ([]domain.Queue, error) {
	return s.repository.ListQueues(ctx)
}
