package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gunturdwiap/testbed/internal/config"
	"github.com/gunturdwiap/testbed/internal/job"
	"github.com/gunturdwiap/testbed/internal/job/jobs"
	"github.com/gunturdwiap/testbed/internal/mailer"
	"github.com/gunturdwiap/testbed/internal/service"
	"github.com/gunturdwiap/testbed/internal/store"
	_ "github.com/lib/pq"
)

// TODO smth smth openapi, smth smth bg job, smth smth obvs
func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.Log.Level, cfg.Log.Format)
	if err := run(context.Background(), logger, cfg); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger, cfg config.Config) error {
	db, err := openDB(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	txer := store.NewTransactor(db)
	us := store.NewUser(db)
	ts := store.NewToken(db)
	ps := store.NewPermission(db)
	js := store.NewJob(db)

	m, err := mailer.New(
		cfg.SMTP.Host,
		cfg.SMTP.Port,
		cfg.SMTP.Username,
		cfg.SMTP.Password,
		cfg.SMTP.Sender,
	)
	if err != nil {
		return err
	}

	jobq := job.NewQueue(js, logger, cfg.JobPollInterval)
	jobq.Register(
		jobs.NewSendWelcomeEmailHandler(us, ts, m),
		jobs.NewSendPasswordResetHandler(us, ts, m),
	)
	jobq.Start(ctx)
	defer jobq.Shutdown()

	userService := service.NewUser(txer, logger, jobq, us, ts, ps)

	user, err := userService.Register(ctx, "Jon", "jon@example.com", "foobar")
	if err != nil {
		return err
	}

	permissions, err := ps.GetAllForUser(ctx, user.ID)
	if err != nil {
		return err
	}
	logger.Info("created",
		slog.Any("user", user),
		slog.Any("permissions", permissions))

	time.Sleep(5 * time.Second)
	if err := us.Delete(ctx, user.ID); err != nil {
		return err
	}

	return nil
}

func openDB(cfg config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DB.DSN)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.DB.MaxOpen)
	db.SetMaxIdleConns(cfg.DB.MaxIdle)
	db.SetConnMaxIdleTime(cfg.DB.MaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func newLogger(level slog.Level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	if format == "text" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}
