package job

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/gunturdwiap/testbed/internal/store"
)

type Type string

type Handler interface {
	Type() Type
	Handle(ctx context.Context, raw []byte) error
}

type Payload interface {
	Type() Type
}

// TODO: limit?
type Queue struct {
	store        *store.JobStore
	logger       *slog.Logger
	handlers     map[Type]Handler
	pollInterval time.Duration

	wg     sync.WaitGroup
	stopCh chan struct{}
	once   sync.Once
}

func NewQueue(store *store.JobStore, logger *slog.Logger, pollInterval time.Duration) *Queue {
	if pollInterval <= 0 {
		pollInterval = time.Second
	}
	return &Queue{
		store:        store,
		logger:       logger,
		handlers:     make(map[Type]Handler),
		pollInterval: pollInterval,
		stopCh:       make(chan struct{}),
	}
}

func (q *Queue) Register(hs ...Handler) {
	for _, h := range hs {
		if h == nil {
			continue
		}
		q.handlers[h.Type()] = h
	}
}

// Enqueue inserts a job
func (q *Queue) Enqueue(ctx context.Context, data Payload) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("jobs: marshal payload: %w", err)
	}

	job := models.Job{
		Type:    string(data.Type()),
		Payload: raw,
		Status:  models.JobStatusPending,
	}

	return q.store.Insert(ctx, &job)
}

// Start launches the background poller goroutine.
func (q *Queue) Start(ctx context.Context) {
	q.wg.Go(func() {
		q.pollLoop(ctx)
	})
}

// Shutdown stops polling for new work and waits for in-flight jobs to finish.
func (q *Queue) Shutdown() {
	q.once.Do(func() {
		close(q.stopCh)
	})
	q.wg.Wait()
}

func (q *Queue) pollLoop(ctx context.Context) {
	ticker := time.NewTicker(q.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-q.stopCh:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			q.drainPending(ctx)
		}
	}
}

func (q *Queue) drainPending(ctx context.Context) {
	for {
		select {
		case <-q.stopCh:
			return
		case <-ctx.Done():
			return
		default:
		}

		job, err := q.store.ClaimNext(ctx)
		if err != nil {
			switch {
			case errors.Is(err, models.ErrRecordNotFound):
				return // no jobs rn (meirl)
			default:
				q.logger.Error("jobs: claim", slog.Any("err", err))
				return
			}
		}

		q.runJob(ctx, job)
	}
}

func (q *Queue) runJob(ctx context.Context, job *models.Job) {
	handler, ok := q.handlers[Type(job.Type)]
	if !ok {
		q.logger.Error("jobs: no handler registered",
			slog.Int64("id", job.ID),
			slog.String("type", job.Type))

		q.updateStatus(context.WithoutCancel(ctx), job, models.JobStatusFailed)
		return
	}

	q.wg.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				q.logger.Error("jobs: panic",
					slog.Int64("id", job.ID),
					slog.String("type", job.Type),
					slog.Any("panic", r),
					slog.String("stack", string(debug.Stack())))

				q.updateStatus(context.Background(), job, models.JobStatusFailed)
			}
		}()

		if err := handler.Handle(ctx, job.Payload); err != nil {
			q.logger.Error("jobs: failed",
				slog.Int64("id", job.ID),
				slog.String("type", job.Type),
				slog.Any("err", err))

			q.updateStatus(context.Background(), job, models.JobStatusFailed)
			return
		}

		q.updateStatus(context.Background(), job, models.JobStatusCompleted)

		q.logger.Debug("jobs: completed",
			slog.Int64("id", job.ID),
			slog.String("type", job.Type))
	})
}

func (q *Queue) updateStatus(ctx context.Context, job *models.Job, status models.JobStatus) {
	if err := q.store.UpdateStatus(ctx, job.ID, status); err != nil {
		q.logger.Error("jobs: update status failed",
			slog.Int64("id", job.ID),
			slog.String("type", job.Type),
			slog.Any("status", status),
			slog.Any("err", err))
	}
}
