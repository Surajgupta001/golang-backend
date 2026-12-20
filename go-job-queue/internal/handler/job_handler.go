package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-job-queue/internal/domain"
	"go-job-queue/internal/service"
)

type JobHandler struct {
	service *service.JobService
}

func NewJobHandler(s *service.JobService) *JobHandler {
	return &JobHandler{service: s}
}

type createJobRequest struct {
	QueueName   string          `json:"queue_name"`
	JobType     string          `json:"job_type"`
	Payload     json.RawMessage `json:"payload"`
	Priority    int             `json:"priority"`
	MaxAttempts int             `json:"max_attempts"`
	AvailableAt *time.Time      `json:"available_at,omitempty"`
}

func (h *JobHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request createJobRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON request body")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "Request body must contain only one JSON object")
		return
	}

	availableAt := time.Time{}
	if request.AvailableAt != nil {
		availableAt = *request.AvailableAt
	}

	input := domain.CreateJobInput{
		QueueName:   request.QueueName,
		JobType:     request.JobType,
		Payload:     request.Payload,
		Priority:    request.Priority,
		MaxAttempts: request.MaxAttempts,
		AvailableAt: availableAt,
	}

	job, reused, err := h.service.Create(
		r.Context(),
		input,
		r.Header.Get("Idempotency-Key"),
	)

	if err != nil {
		writeJobError(w, err)
		return
	}

	status := http.StatusCreated
	if reused {
		status = http.StatusOK
	}

	writeJSON(w, status, map[string]interface{}{
		"data": job,
		"meta": map[string]bool{
			"idempotent_replay": reused,
		},
	})
}

func (h *JobHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	job, err := h.service.GetByID(r.Context(), r.PathValue("id"))

	if err != nil {
		writeJobError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": job,
	})
}

func (h *JobHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit := 20
	offset := 0

	if value := query.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_filter", "limit must be an integer")
			return
		}
		limit = parsed
	}

	if value := query.Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "invalid_filter", "offset must be an integer")
			return
		}
		offset = parsed
	}

	result, err := h.service.List(r.Context(), domain.JobFilter{
		QueueName: strings.TrimSpace(query.Get("queue")),
		Status:    domain.JobStatus(query.Get("status")),
		Limit:     limit,
		Offset:    offset,
	})

	if err != nil {
		writeJobError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": result.Items,
		"pagination": map[string]interface{}{
			"total":  result.Total,
			"limit":  result.Limit,
			"offset": result.Offset,
		},
	})
}

func (h *JobHandler) ListQueues(w http.ResponseWriter, r *http.Request) {
	queues, err := h.service.ListQueues(r.Context())

	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to retrieve queues")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": queues,
	})
}

func writeJobError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrJobNotFound):
		writeAPIError(w, http.StatusNotFound, "job_not_found", "Job does not exist")

	case errors.Is(err, domain.ErrQueueNotFound):
		writeAPIError(w, http.StatusBadRequest, "queue_not_found", "The requested queue does not exist")

	case errors.Is(err, domain.ErrInvalidJob),
		errors.Is(err, domain.ErrInvalidFilter):
		writeAPIError(w, http.StatusBadRequest, "validation_error", err.Error())

	default:
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "An unexpected error occurred")
	}
}

func writeAPIError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
