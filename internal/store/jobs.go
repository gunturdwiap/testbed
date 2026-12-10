package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gunturdwiap/testbed/internal/model"
)

type JobStore struct {
	db *sql.DB
}

func NewJob(db *sql.DB) *JobStore {
	return &JobStore{db: db}
}

func (s *JobStore) Insert(ctx context.Context, job *model.Job) error {
	query := `
		INSERT INTO jobs (type, status, payload)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	args := []any{job.Type, job.Status, job.Payload}

	return querier(ctx, s.db).QueryRowContext(ctx, query, args...).Scan(
		&job.ID,
		&job.CreatedAt,
	)

}

func (s *JobStore) ClaimNext(ctx context.Context) (*model.Job, error) {
	query := `
		UPDATE jobs
		SET status = $1
		WHERE id = (
			SELECT id FROM jobs
			WHERE status = $2
			ORDER BY created_at ASC, id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, type, status, payload, created_at
	`
	args := []any{model.StatusRunning, model.StatusPending}

	var job model.Job
	err := querier(ctx, s.db).QueryRowContext(ctx, query, args...).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.Payload,
		&job.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, model.ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &job, nil
}

func (s *JobStore) UpdateStatus(ctx context.Context, id int64, status model.JobStatus) error {
	query := `
		UPDATE jobs
		SET status = $1
		WHERE id = $2
	`
	args := []any{id, status}

	_, err := querier(ctx, s.db).ExecContext(ctx, query, args...)
	return err
}
