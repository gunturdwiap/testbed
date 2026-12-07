package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gunturdwiap/tempe/internal/model"
	"github.com/gunturdwiap/tempe/internal/store"
)

type Handler func(ctx context.Context, payload []byte) error

type Queue struct {
	store        *store.JobStore
	logger       *slog.Logger
	handlers     map[model.JobType]Handler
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
		handlers:     make(map[model.JobType]Handler),
		pollInterval: pollInterval,
		stopCh:       make(chan struct{}),
	}
}

func (q *Queue) Register(typ model.JobType, h Handler) {
	q.handlers[typ] = h
}

// Enqueue inserts a job inside an existing tx (or pass *sql.DB if outside a tx).
func (q *Queue) Enqueue(ctx context.Context, typ model.JobType, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("jobs: marshal payload: %w", err)
	}

	job := model.Job{
		Type:    typ,
		Payload: raw,
		Status:  model.StatusPending,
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
			case errors.Is(err, model.ErrRecordNotFound):
				return // no pending jobs left right now
			default:
				q.logger.Error("jobs: claim", slog.Any("err", err))
				return
			}
		}

		q.runJob(ctx, job)
	}
}

func (q *Queue) runJob(ctx context.Context, job *model.Job) {
	handler, ok := q.handlers[job.Type]
	if !ok {
		q.logger.Error("jobs: no handler registered",
			slog.String("type", string(job.Type)),
			slog.Int64("id", job.ID))
		_ = q.store.UpdateStatus(ctx, job.ID, model.StatusFailed)
		return
	}

	q.wg.Go(func() {
		if err := handler(ctx, job.Payload); err != nil {
			q.logger.Error("jobs: failed",
				slog.String("type", string(job.Type)),
				slog.Int64("id", job.ID),
				slog.Any("err", err))

			_ = q.store.UpdateStatus(context.Background(), job.ID, model.StatusFailed)
			return
		}

		if err := q.store.UpdateStatus(context.Background(), job.ID, model.StatusCompleted); err != nil {
			q.logger.Error("jobs: mark completed failed",
				slog.Int64("id", job.ID),
				slog.Any("err", err))
		}
	})
}
