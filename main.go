package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"

	"github.com/gunturdwiap/tempe/internal/model"
	"github.com/gunturdwiap/tempe/internal/store"
	_ "github.com/lib/pq"
)

// TODO smth smth openapi, smth smth bg job, smth smth obvs
func main() {
	// TODO real db, migrations
	db, err := sql.Open("postgres", "postgres://foobar:pa55word@localhost/foobar?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	txer := store.NewTransactor(db)
	us := store.NewUser(db)

	var user *model.User
	err = txer.Run(context.Background(), func(ctx context.Context) error {
		var err error
		user, err = us.Get(ctx, 1)
		if err != nil {
			return err
		}
		user, err = us.Get(ctx, 1)
		if err != nil {
			return err
		}
		user, err = us.Get(ctx, 1)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("got", slog.Any("user", user))
}
