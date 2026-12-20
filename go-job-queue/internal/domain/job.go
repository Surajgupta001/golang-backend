package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type JobStatus string

const (
	JobStatusQueued    JobStatus = "queued"
	JobStatusRunning   JobStatus = "running"
	JobStatusRetryWait JobStatus = "retry_wait"
	JobStatusCompleted JobStatus = "completed"
	JobStatusDead      JobStatus = "dead"
	JobStatusCancelled JobStatus = "cancelled"
)

var (
	ErrJobNotFound   = errors.New("job not found")
	ErrQueueNotFound = errors.New("queue not found")
	ErrInvalidJob    = errors.New("invalid job")
	ErrInvalidFilter = errors.New("invalid filter")
)

type Job struct {
	ID          uuid.UUID       `json:"id"`
	QueueName   string          `json:"queue_name"`
	JobType     string          `json:"job_type"`
	Payload     json.RawMessage `json:"payload"`
	Status      JobStatus       `json:"status"`
	Priority    int             `json:"priority"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	AvailableAt time.Time       `json:"available_at"`
	LastError   *string         `json:"last_error,omitempty"`
	Result      json.RawMessage `json:"result,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
}

type Queue struct {
	Name           string    `json:"name"`
	MaxConcurrency int       `json:"max_concurrency"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateJobInput struct {
	QueueName   string
	JobType     string
	Payload     json.RawMessage
	Priority    int
	MaxAttempts int
	AvailableAt time.Time
}

type JobFilter struct {
	QueueName string
	Status    JobStatus
	Limit     int
	Offset    int
}

type JobList struct {
	Items  []Job `json:"items"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}
