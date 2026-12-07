package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"time"

	"github.com/gunturdwiap/tempe/internal/jobs"
	"github.com/gunturdwiap/tempe/internal/model"
	"github.com/gunturdwiap/tempe/internal/service"
	"github.com/gunturdwiap/tempe/internal/store"
	_ "github.com/lib/pq"
)

const dsn = "postgres://tempe:pa55word@localhost/tempe?sslmode=disable"

// TODO smth smth openapi, smth smth bg job, smth smth obvs
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	if err := run(logger); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	db, err := openDB(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	txer := store.NewTransactor(db)
	us := store.NewUser(db)
	ts := store.NewToken(db)
	ps := store.NewPermission(db)
	js := store.NewJob(db)

	// TODO
	mailer := noopMailer()

	jobq := jobs.NewQueue(js, logger, 3*time.Second)
	userService := service.NewUser(txer, logger, jobq, mailer, us, ps, ts)

	jobq.Register(model.SendWelcomeEmail, userService.HandleSendWelcomeEmail)
	jobq.Start(context.Background())
	defer jobq.Shutdown()

	user, err := userService.Register("Jon", "jon@example.com", "foobar")
	if err != nil {
		return err
	}

	permissions, err := ps.GetAllForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	logger.Info("created",
		slog.Any("user", user),
		slog.Any("permissions", permissions))

	time.Sleep(5 * time.Second)
	if err := us.Delete(context.Background(), user.ID); err != nil {
		return err
	}

	return nil
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

type mailfn func(recipient string, templateFile string, data any) error

func (mf mailfn) Send(recipient string, templateFile string, data any) error {
	return mf(recipient, templateFile, data)
}

func noopMailer() mailfn {
	return func(string, string, any) error { return nil }
}
