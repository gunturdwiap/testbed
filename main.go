package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"time"

	"github.com/gunturdwiap/tempe/internal/model"
	"github.com/gunturdwiap/tempe/internal/store"
	_ "github.com/lib/pq"
)

// TODO smth smth openapi, smth smth bg job, smth smth obvs
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	db, err := openDB("postgres://tempe:pa55word@localhost/tempe?sslmode=disable")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	txer := store.NewTransactor(db)
	us := store.NewUser(db)
	ts := store.NewToken(db)
	ps := store.NewPermission(db)

	user := model.User{
		Name:  "Jon Lee",
		Email: "jonlee@example.com",
	}
	if err = user.Password.Set("foobar"); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	var token model.Token
	var permissions model.Permissions
	err = txer.Run(context.Background(), func(ctx context.Context) error {
		if err = us.Insert(ctx, &user); err != nil {
			return err
		}

		if err = ps.AddForUser(ctx, user.ID, model.PermissionRead, model.PermissionWrite); err != nil {
			return err
		}

		token = model.NewToken(user.ID, time.Minute, model.ScopeActivation)
		if err = ts.Insert(ctx, &token); err != nil {
			return err
		}

		permissions, err = ps.GetAllForUser(ctx, user.ID)
		if err != nil {
			return err
		}

		if err = ts.DeleteAllForUser(ctx, model.ScopeActivation, user.ID); err != nil {
			return err
		}

		return us.Delete(ctx, user.ID)
	})

	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Info("created",
		slog.Any("user", user),
		slog.Any("permissions", permissions),
		slog.Any("token", token))

	if _, err = us.Get(context.Background(), user.ID); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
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
