-- +goose Up
CREATE TABLE IF NOT EXISTS jobs (
    id BIGSERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed'
    payload JSONB NOT NULL,
    created_at timestamp(0) with time zone NOT NULL DEFAULT NOW(),
);

-- +goose Down
DROP TABLE IF EXISTS jobs;

