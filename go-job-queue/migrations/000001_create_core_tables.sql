-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE
    queues (
        name VARCHAR(100) PRIMARY KEY,
        max_concurrency INTEGER NOT NULL DEFAULT 10 CHECK (max_concurrency > 0),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

INSERT INTO
    queues (name)
VALUES
    ('default'),
    ('emails'),
    ('reports');

CREATE TABLE
    jobs (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        queue_name VARCHAR(100) NOT NULL REFERENCES queues (name),
        job_type VARCHAR(150) NOT NULL,
        payload JSONB NOT NULL,
        status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (
            status IN (
                'queued',
                'running',
                'retry_wait',
                'completed',
                'dead',
                'cancelled'
            )
        ),
        priority INTEGER NOT NULL DEFAULT 0,
        attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
        max_attempts INTEGER NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
        available_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        locked_by VARCHAR(150),
        locked_until TIMESTAMPTZ,
        last_error TEXT,
        result JSONB,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        completed_at TIMESTAMPTZ
    );

CREATE INDEX idx_jobs_ready ON jobs (queue_name, priority DESC, available_at ASC)
WHERE
    status = 'queued';

CREATE INDEX idx_jobs_expired_leases ON jobs (locked_until)
WHERE
    status = 'running';

CREATE INDEX idx_jobs_created_at ON jobs (created_at DESC);

CREATE TABLE
    job_attempts (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        job_id UUID NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
        attempt_number INTEGER NOT NULL,
        worker_id VARCHAR(150) NOT NULL,
        started_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        finished_at TIMESTAMPTZ,
        status VARCHAR(20) NOT NULL,
        error TEXT,
        result JSONB,
        UNIQUE (job_id, attempt_number)
    );

CREATE INDEX idx_job_attempts_job_id ON job_attempts (job_id);

CREATE TABLE
    outbox_events (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        aggregate_id UUID NOT NULL,
        event_type VARCHAR(100) NOT NULL,
        payload JSONB NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        published_at TIMESTAMPTZ
    );

CREATE INDEX idx_outbox_unpublished ON outbox_events (id)
WHERE
    published_at IS NULL;

CREATE TABLE
    idempotency_keys (
        key VARCHAR(255) PRIMARY KEY,
        job_id UUID NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

CREATE TABLE
    workers (
        id VARCHAR(150) PRIMARY KEY,
        hostname VARCHAR(255) NOT NULL,
        last_heartbeat TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        status VARCHAR(20) NOT NULL DEFAULT 'active',
        registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
    );

-- +goose Down
DROP TABLE IF EXISTS workers;

DROP TABLE IF EXISTS idempotency_keys;

DROP TABLE IF EXISTS outbox_events;

DROP TABLE IF EXISTS job_attempts;

DROP TABLE IF EXISTS jobs;

DROP TABLE IF EXISTS queues;

-- pgcrypto is deliberately not dropped.